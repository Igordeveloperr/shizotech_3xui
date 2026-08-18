package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/web/entity"
	"github.com/mymmrac/telego"
)

func setWebhookTestState(updates chan telego.Update, secret string, running bool) {
	tgBotMutex.Lock()
	webhookUpdates = updates
	webhookSecret = secret
	isRunning = running
	tgBotMutex.Unlock()
}

func resetWebhookTestState() {
	setWebhookTestState(nil, "", false)
}

func TestWebhookHTTPHandlerAcceptsAuthenticatedUpdate(t *testing.T) {
	t.Cleanup(resetWebhookTestState)
	updates := make(chan telego.Update, 1)
	setWebhookTestState(updates, "test-secret", true)

	req := httptest.NewRequest(http.MethodPost, TelegramWebhookRoute, strings.NewReader(`{"update_id":42}`))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "test-secret")
	rec := httptest.NewRecorder()

	new(Tgbot).WebhookHTTPHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	select {
	case update := <-updates:
		if update.UpdateID != 42 {
			t.Fatalf("expected update ID 42, got %d", update.UpdateID)
		}
	default:
		t.Fatal("expected the update to be queued")
	}
}

func TestWebhookHTTPHandlerRejectsWrongSecret(t *testing.T) {
	t.Cleanup(resetWebhookTestState)
	updates := make(chan telego.Update, 1)
	setWebhookTestState(updates, "test-secret", true)

	req := httptest.NewRequest(http.MethodPost, TelegramWebhookRoute, strings.NewReader(`{"update_id":42}`))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "wrong-secret")
	rec := httptest.NewRecorder()

	new(Tgbot).WebhookHTTPHandler(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
	if len(updates) != 0 {
		t.Fatal("unauthenticated update must not be queued")
	}
}

func TestWebhookHTTPHandlerAsksTelegramToRetryWhenBufferIsFull(t *testing.T) {
	t.Cleanup(resetWebhookTestState)
	updates := make(chan telego.Update, 1)
	updates <- telego.Update{UpdateID: 1}
	setWebhookTestState(updates, "test-secret", true)

	req := httptest.NewRequest(http.MethodPost, TelegramWebhookRoute, strings.NewReader(`{"update_id":42}`))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "test-secret")
	rec := httptest.NewRecorder()

	new(Tgbot).WebhookHTTPHandler(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestWebhookHTTPHandlerRejectsOversizedUpdate(t *testing.T) {
	t.Cleanup(resetWebhookTestState)
	updates := make(chan telego.Update, 1)
	setWebhookTestState(updates, "test-secret", true)

	body := `{"update_id":42,"padding":"` + strings.Repeat("x", maxWebhookBodySize) + `"}`
	req := httptest.NewRequest(http.MethodPost, TelegramWebhookRoute, strings.NewReader(body))
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "test-secret")
	rec := httptest.NewRecorder()

	new(Tgbot).WebhookHTTPHandler(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected status %d, got %d", http.StatusRequestEntityTooLarge, rec.Code)
	}
}

func TestDeriveWebhookSecretIsStableAndTokenSpecific(t *testing.T) {
	first := deriveWebhookSecret([]byte("panel-secret"), "123:token")
	second := deriveWebhookSecret([]byte("panel-secret"), "123:token")
	other := deriveWebhookSecret([]byte("panel-secret"), "456:token")

	if first != second {
		t.Fatal("expected deterministic webhook secret")
	}
	if first == other {
		t.Fatal("different bot tokens must produce different webhook secrets")
	}
	if len(first) != 64 {
		t.Fatalf("expected a 64-character secret, got %d", len(first))
	}
}

func TestValidateSettingsURLsRequiresHTTPSWebhook(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "empty", url: "", wantErr: false},
		{name: "https", url: "https://panel.example.com/telegram-webhook", wantErr: false},
		{name: "http", url: "http://panel.example.com/telegram-webhook", wantErr: true},
		{name: "query", url: "https://panel.example.com/telegram-webhook?token=secret", wantErr: true},
		{name: "fragment", url: "https://panel.example.com/telegram-webhook#fragment", wantErr: true},
		{name: "credentials", url: "https://user:pass@panel.example.com/telegram-webhook", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			settings := &entity.AllSetting{TgBotWebhookURL: test.url}
			err := validateSettingsURLs(settings)
			if test.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestValidateSettingsURLsRequiresSecureDonationURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "empty", url: "", wantErr: false},
		{name: "https", url: "https://www.donationalerts.com/r/project", wantErr: false},
		{name: "https query", url: "https://www.donationalerts.com/r/project?ref=telegram", wantErr: false},
		{name: "http", url: "http://www.donationalerts.com/r/project", wantErr: true},
		{name: "credentials", url: "https://user:pass@www.donationalerts.com/r/project", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			settings := &entity.AllSetting{TgDonationURL: test.url}
			err := validateSettingsURLs(settings)
			if test.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
