package wxpusher

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/crazy-max/diun/v4/internal/model"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

const accepted = `{"code":1000,"success":true,"data":[{"code":1000}]}`

func TestSend(t *testing.T) {
	cfg := (&model.NotifWxPusher{}).GetDefaults()
	cfg.TokenFile = filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(cfg.TokenFile, []byte("SPT_fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	n := New(cfg, model.Meta{Hostname: "private-host", UserAgent: "test-agent"})
	if n.Name() != "wxpusher" {
		t.Fatal("unexpected notifier name")
	}
	want := "Diun image event: update"
	wantToken := "SPT_fixture"
	calls := 0
	n.Handler.(*Client).transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		calls++
		if r.URL.String() != "https://wxpusher.zjiecode.com/api/send/message/simple-push" || r.Method != http.MethodPost ||
			r.Header.Get("Content-Type") != "application/json" || r.UserAgent() != "test-agent" {
			t.Fatal("unexpected request")
		}
		if _, ok := r.Context().Deadline(); !ok {
			t.Fatal("missing timeout")
		}
		var body map[string]any
		if json.NewDecoder(r.Body).Decode(&body) != nil || len(body) != 3 || body["spt"] != wantToken ||
			body["content"] != want || body["contentType"] != float64(1) {
			t.Fatal("unexpected request body")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(accepted))}, nil
	})
	entry := model.NotifEntry{Status: model.ImageStatusUpdate, Provider: "private-provider", Metadata: map[string]string{"key": "private-value"}}
	if err := n.Send(entry); err != nil {
		t.Fatal(err)
	}
	cfg.Token = "SPT_override"
	wantToken = cfg.Token
	cfg.TemplateBody = "镜像事件 {{ .Entry.Status }} 📦"
	want = "镜像事件 update 📦"
	if err := n.Send(entry); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("expected exactly one request per event")
	}
}

func TestRejected(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{"transport", 0, ""},
		{"redirect", 307, accepted},
		{"http", 503, accepted},
		{"invalid JSON", 200, "SPT_fixture"},
		{"trailing bytes", 200, accepted + "x"},
		{"too large", 200, accepted + strings.Repeat(" ", 64<<10)},
		{"request", 200, `{"code":1001,"msg":"SPT_fixture","data":[{"code":1000}]}`},
		{"request flag", 200, `{"code":1000,"success":false,"data":[{"code":1000}]}`},
		{"missing receipt", 200, `{"code":1000}`},
		{"empty", 200, `{"code":1000,"data":[]}`},
		{"unexpected count", 200, `{"code":1000,"data":[{"code":1000},{"code":1000}]}`},
		{"recipient", 200, `{"code":1000,"data":[{"code":1001,"msg":"SPT_fixture"}]}`},
		{"recipient flag", 200, `{"code":1000,"data":[{"code":1000,"success":false}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := (&model.NotifWxPusher{}).GetDefaults()
			cfg.Token = "SPT_fixture"
			calls := 0
			client := &Client{cfg: cfg, transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				defer r.Body.Close()
				calls++
				if calls > 1 {
					t.Fatal("request replayed")
				}
				if tt.status == 0 {
					return nil, errors.New("SPT_fixture")
				}
				return &http.Response{
					StatusCode: tt.status,
					Header:     http.Header{"Location": {"https://example.invalid/"}},
					Body:       io.NopCloser(strings.NewReader(tt.body)),
				}, nil
			})}
			err := client.Send(model.NotifEntry{Status: model.ImageStatusNew})
			if calls != 1 || err == nil || strings.Contains(err.Error(), cfg.Token) {
				t.Fatal("expected one request and a sanitized error")
			}
		})
	}
}

func TestInvalidConfig(t *testing.T) {
	cfg := (&model.NotifWxPusher{}).GetDefaults()
	c := &Client{cfg: cfg, transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		t.Fatal("unexpected request")
		return nil, nil
	})}
	for _, token := range []string{"", "AT_fixture", "SPT_", "SPT_bad\nvalue"} {
		cfg.Token = token
		if c.Send(model.NotifEntry{}) == nil {
			t.Fatal("expected invalid token error")
		}
	}
	cfg.Token = ""
	cfg.TokenFile = filepath.Join(t.TempDir(), "untrimmed")
	if err := os.WriteFile(cfg.TokenFile, []byte("SPT_fixture\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if c.Send(model.NotifEntry{}) == nil {
		t.Fatal("a trailing newline must not be silently trimmed")
	}
	cfg.TokenFile = filepath.Join(t.TempDir(), "missing")
	if err := c.Send(model.NotifEntry{}); err == nil || strings.Contains(err.Error(), cfg.TokenFile) {
		t.Fatal("expected a sanitized file error")
	}
	cfg.Token = "SPT_fixture"
	*cfg.Timeout = 0
	if c.Send(model.NotifEntry{}) == nil {
		t.Fatal("expected invalid timeout error")
	}
	cfg.SetDefaults()
	for _, tpl := range []string{"", "{{ .Missing }}", "  "} {
		cfg.TemplateBody = tpl
		if c.Send(model.NotifEntry{}) == nil {
			t.Fatal("expected template error")
		}
	}
}
