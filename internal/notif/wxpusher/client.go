package wxpusher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/crazy-max/diun/v4/internal/model"
	"github.com/crazy-max/diun/v4/internal/msg"
	"github.com/crazy-max/diun/v4/internal/notif/notifier"
	"github.com/crazy-max/diun/v4/internal/secret"
)

const endpoint = "https://wxpusher.zjiecode.com/api/send/message/simple-push"

var personalToken = regexp.MustCompile(`^SPT_[a-zA-Z0-9_-]+$`)

// Client sends personal notifications through WxPusher.
type Client struct {
	cfg       *model.NotifWxPusher
	meta      model.Meta
	transport http.RoundTripper
}

// New creates a WxPusher notifier.
func New(config *model.NotifWxPusher, meta model.Meta) notifier.Notifier {
	return notifier.Notifier{Handler: &Client{cfg: config, meta: meta}}
}

func (c *Client) Name() string {
	return "wxpusher"
}

// Send submits the rendered plain text for a single recipient.
func (c *Client) Send(entry model.NotifEntry) error {
	token, err := secret.GetSecret(c.cfg.Token, c.cfg.TokenFile)
	if err != nil {
		return errors.New("cannot read WxPusher token")
	}
	if !personalToken.MatchString(token) {
		return errors.New("invalid WxPusher personal token")
	}
	if c.cfg.Timeout == nil || *c.cfg.Timeout <= 0 {
		return errors.New("invalid WxPusher timeout")
	}
	message, err := msg.New(msg.Options{Meta: c.meta, Entry: entry})
	if err != nil {
		return errors.New("cannot initialize WxPusher message")
	}
	body, err := message.RenderTemplate("body", c.cfg.TemplateBody)
	if err != nil || len(bytes.TrimSpace(body)) == 0 {
		return errors.New("cannot render WxPusher message")
	}

	payload, err := json.Marshal(struct {
		Token       string `json:"spt"`
		Content     string `json:"content"`
		ContentType int    `json:"contentType"`
	}{Token: token, Content: string(body), ContentType: 1})
	if err != nil {
		return errors.New("cannot encode WxPusher message")
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return errors.New("cannot create WxPusher request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.meta.UserAgent)
	client := http.Client{
		Timeout:   *c.cfg.Timeout,
		Transport: c.transport,
		// Never replay a POST containing the personal token at another URL.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("WxPusher request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("unexpected WxPusher HTTP status")
	}

	const limit = 64 << 10
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(b) > limit {
		return errors.New("cannot read WxPusher response")
	}
	var result struct {
		Code    int   `json:"code"`
		Success *bool `json:"success"`
		Data    []struct {
			Code    int   `json:"code"`
			Success *bool `json:"success"`
		} `json:"data"`
	}
	if json.Unmarshal(b, &result) != nil || result.Code != 1000 || (result.Success != nil && !*result.Success) {
		return errors.New("WxPusher did not accept the request")
	}
	if len(result.Data) != 1 || result.Data[0].Code != 1000 || (result.Data[0].Success != nil && !*result.Data[0].Success) {
		return errors.New("WxPusher did not accept the message for the recipient")
	}
	return nil
}
