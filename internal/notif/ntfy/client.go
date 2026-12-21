package ntfy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/crazy-max/diun/v4/internal/httputil"
	"github.com/crazy-max/diun/v4/internal/model"
	"github.com/crazy-max/diun/v4/internal/msg"
	"github.com/crazy-max/diun/v4/internal/notif/notifier"
	"github.com/crazy-max/diun/v4/internal/secret"
	"github.com/pkg/errors"
)

// Client represents an active ntfy notification object
type Client struct {
	*notifier.Notifier
	cfg  *model.NotifNtfy
	meta model.Meta
}

// New creates a new ntfy notification instance
func New(config *model.NotifNtfy, meta model.Meta) notifier.Notifier {
	return notifier.Notifier{
		Handler: &Client{
			cfg:  config,
			meta: meta,
		},
	}
}

// Name returns notifier's name
func (c *Client) Name() string {
	return "ntfy"
}

// Send creates and sends a ntfy notification with an entry
func (c *Client) Send(entry model.NotifEntry) error {
	message, err := msg.New(msg.Options{
		Meta:          c.meta,
		Entry:         entry,
		TemplateTitle: c.cfg.TemplateTitle,
		TemplateBody:  c.cfg.TemplateBody,
	})
	if err != nil {
		return err
	}

	title, body, err := message.RenderMarkdown()
	if err != nil {
		return err
	}

	iconRender, err := message.RenderTemplate("icon", c.cfg.Icon)
	if err != nil {
		return err
	}
	icon := string(iconRender)
	// text/template prints "<no value>" for a missing metadata key
	if icon == "" || strings.Contains(icon, "<no value>") {
		icon = c.meta.Logo
	}

	var click string
	if c.cfg.Click != "" {
		clickRender, err := message.RenderTemplate("click", c.cfg.Click)
		if err != nil {
			return err
		}
		click = string(clickRender)
	}

	dataBuf := new(bytes.Buffer)
	if err := json.NewEncoder(dataBuf).Encode(struct {
		Topic    string   `json:"topic"`
		Message  string   `json:"message"`
		Title    string   `json:"title"`
		Priority int      `json:"priority"`
		Tags     []string `json:"tags"`
		Icon     string   `json:"icon,omitempty"`
		Click    string   `json:"click,omitempty"`
		Markdown bool     `json:"markdown"`
	}{
		Topic:    c.cfg.Topic,
		Message:  string(body),
		Title:    string(title),
		Priority: c.cfg.Priority,
		Tags:     c.cfg.Tags,
		Icon:     icon,
		Click:    click,
		Markdown: true,
	}); err != nil {
		return err
	}

	u, err := url.Parse(c.cfg.Endpoint)
	if err != nil {
		return err
	}

	q := u.Query()
	u.RawQuery = q.Encode()

	cancelCtx, cancel := context.WithCancelCause(context.Background())
	timeoutCtx, _ := context.WithTimeoutCause(cancelCtx, *c.cfg.Timeout, errors.WithStack(context.DeadlineExceeded)) //nolint:govet // no need to manually cancel this context as we already rely on parent
	defer func() { cancel(errors.WithStack(context.Canceled)) }()

	hc, err := httputil.NewClient(c.cfg.Proxy, c.cfg.TLSSkipVerify, c.cfg.TLSCACertFiles)
	if err != nil {
		return errors.Wrap(err, "cannot create HTTP client for ntfy notifier")
	}

	req, err := http.NewRequestWithContext(timeoutCtx, "POST", u.String(), dataBuf)
	if err != nil {
		return err
	}

	for key, value := range c.cfg.Headers {
		req.Header.Add(key, value)
	}

	if token, err := secret.GetSecret(c.cfg.Token, c.cfg.TokenFile); err == nil && token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.meta.UserAgent)

	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody struct {
			Error            string `json:"error"`
			ErrorCode        int    `json:"errorCode"`
			ErrorDescription string `json:"errorDescription"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
			return errors.Wrapf(err, "cannot decode JSON error response for HTTP %d %s status", resp.StatusCode, http.StatusText(resp.StatusCode))
		}
		return errors.Errorf("%d %s: %s", errBody.ErrorCode, errBody.Error, errBody.ErrorDescription)
	}

	return nil
}
