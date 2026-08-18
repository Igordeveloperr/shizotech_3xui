package service

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/mhsanaei/3x-ui/v3/database"
	"github.com/mhsanaei/3x-ui/v3/database/model"
)

func TestClaimTelegramUserIDUpdatesCanonicalClientAndInbound(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)
	if err := database.InitDB(filepath.Join(dbDir, "3x-ui.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	client := model.Client{
		ID:     "ce8d33df-3a64-4f10-8f9b-91c3a8e0c100",
		Email:  "alice@example.com",
		Enable: true,
	}
	settings, err := json.Marshal(map[string]any{
		"clients":    []model.Client{client},
		"decryption": "none",
	})
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}
	inbound := &model.Inbound{
		Tag:      "claim-test",
		Enable:   true,
		Port:     10100,
		Protocol: model.VLESS,
		Settings: string(settings),
	}
	db := database.GetDB()
	if err := db.Create(inbound).Error; err != nil {
		t.Fatalf("create inbound: %v", err)
	}

	svc := ClientService{}
	if err := svc.SyncInbound(nil, inbound.Id, []model.Client{client}); err != nil {
		t.Fatalf("SyncInbound: %v", err)
	}

	const telegramID int64 = 123456789
	status, err := svc.ClaimTelegramUserID("  ALICE@example.com ", telegramID)
	if err != nil {
		t.Fatalf("ClaimTelegramUserID: %v", err)
	}
	if status != TelegramClaimed {
		t.Fatalf("status = %v, want %v", status, TelegramClaimed)
	}

	var record model.ClientRecord
	if err := db.Where("email = ?", client.Email).First(&record).Error; err != nil {
		t.Fatalf("load client record: %v", err)
	}
	if record.TgID != telegramID {
		t.Fatalf("canonical tgId = %d, want %d", record.TgID, telegramID)
	}

	var updatedInbound model.Inbound
	if err := db.First(&updatedInbound, inbound.Id).Error; err != nil {
		t.Fatalf("reload inbound: %v", err)
	}
	var decoded struct {
		Clients []model.Client `json:"clients"`
	}
	if err := json.Unmarshal([]byte(updatedInbound.Settings), &decoded); err != nil {
		t.Fatalf("decode updated settings: %v", err)
	}
	if len(decoded.Clients) != 1 || decoded.Clients[0].TgID != telegramID {
		t.Fatalf("inbound clients = %#v, want tgId %d", decoded.Clients, telegramID)
	}

	claimed, err := svc.HasTelegramUserID(telegramID)
	if err != nil || !claimed {
		t.Fatalf("HasTelegramUserID = %v, %v; want true, nil", claimed, err)
	}
	ids, err := svc.ListTelegramUserIDs()
	if err != nil {
		t.Fatalf("ListTelegramUserIDs: %v", err)
	}
	if len(ids) != 1 || ids[0] != telegramID {
		t.Fatalf("Telegram IDs = %#v, want [%d]", ids, telegramID)
	}
	ownsEmail, err := svc.TelegramUserOwnsEmail(telegramID, "ALICE@example.com")
	if err != nil || !ownsEmail {
		t.Fatalf("TelegramUserOwnsEmail = %v, %v; want true, nil", ownsEmail, err)
	}
	ownsEmail, err = svc.TelegramUserOwnsEmail(telegramID+1, client.Email)
	if err != nil || ownsEmail {
		t.Fatalf("TelegramUserOwnsEmail for other ID = %v, %v; want false, nil", ownsEmail, err)
	}

	status, err = svc.ClaimTelegramUserID(client.Email, 987654321)
	if err != nil {
		t.Fatalf("second ClaimTelegramUserID: %v", err)
	}
	if status != TelegramClaimAlreadyAssigned {
		t.Fatalf("second status = %v, want %v", status, TelegramClaimAlreadyAssigned)
	}
}

func TestClaimTelegramUserIDRejectsUnknownEmail(t *testing.T) {
	dbDir := t.TempDir()
	t.Setenv("XUI_DB_FOLDER", dbDir)
	if err := database.InitDB(filepath.Join(dbDir, "3x-ui.db")); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })

	status, err := new(ClientService).ClaimTelegramUserID("missing@example.com", 123)
	if err != nil {
		t.Fatalf("ClaimTelegramUserID: %v", err)
	}
	if status != TelegramClaimEmailNotFound {
		t.Fatalf("status = %v, want %v", status, TelegramClaimEmailNotFound)
	}
}
