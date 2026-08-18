package service

import "testing"

func resetTelegramPreviewTestState() {
	telegramPreviewMu.Lock()
	telegramClientPreview = map[int64]bool{}
	telegramPreviewMu.Unlock()
}

func TestTelegramClientPreviewRequiresTestModeAndAdmin(t *testing.T) {
	const adminID int64 = 1001
	const clientID int64 = 2002

	previousAdmins := adminIds
	adminIds = []int64{adminID}
	resetTelegramPreviewTestState()
	t.Cleanup(func() {
		adminIds = previousAdmins
		resetTelegramPreviewTestState()
	})

	t.Setenv(testModeEnv, "false")
	if setTelegramClientPreview(adminID, true) {
		t.Fatal("preview must stay unavailable when test mode is disabled")
	}
	if telegramClientPreviewEnabled(adminID) {
		t.Fatal("admin must not enter preview while test mode is disabled")
	}

	t.Setenv(testModeEnv, "true")
	if setTelegramClientPreview(clientID, true) {
		t.Fatal("a regular client must never be allowed to switch roles")
	}
	if telegramClientPreviewEnabled(clientID) {
		t.Fatal("regular client unexpectedly entered the admin test flow")
	}

	if !setTelegramClientPreview(adminID, true) {
		t.Fatal("configured admin should be allowed to enable client preview")
	}
	if !telegramClientPreviewEnabled(adminID) {
		t.Fatal("admin client preview was not enabled")
	}
	if !setTelegramClientPreview(adminID, false) {
		t.Fatal("configured admin should be allowed to leave client preview")
	}
	if telegramClientPreviewEnabled(adminID) {
		t.Fatal("admin client preview was not cleared")
	}
}
