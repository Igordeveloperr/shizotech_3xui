package service

import (
	"strconv"
	"testing"
	"time"
)

func TestDonationBroadcastDueUsesConfiguredInterval(t *testing.T) {
	setupSettingTestDB(t)
	settings := &SettingService{}
	if err := settings.saveSetting("tgDonationEnable", "true"); err != nil {
		t.Fatal(err)
	}
	if err := settings.saveSetting("tgDonationDays", "7"); err != nil {
		t.Fatal(err)
	}

	botService := new(Tgbot)
	eightDaysAgo := time.Now().Add(-8 * 24 * time.Hour).Unix()
	if err := settings.saveSetting("tgDonationLastSentAt", strconv.FormatInt(eightDaysAgo, 10)); err != nil {
		t.Fatal(err)
	}
	if !botService.IsDonationBroadcastDue() {
		t.Fatal("expected a broadcast to be due after eight days")
	}

	if err := settings.saveSetting("tgDonationLastSentAt", strconv.FormatInt(time.Now().Unix(), 10)); err != nil {
		t.Fatal(err)
	}
	if botService.IsDonationBroadcastDue() {
		t.Fatal("broadcast must not be due immediately after the previous send")
	}

	if err := settings.saveSetting("tgDonationEnable", "false"); err != nil {
		t.Fatal(err)
	}
	if botService.IsDonationBroadcastDue() {
		t.Fatal("disabled automatic broadcasts must never be due")
	}
}
