package job

import (
	"github.com/mhsanaei/3x-ui/v3/logger"
	"github.com/mhsanaei/3x-ui/v3/web/service"
)

// DonationBroadcastJob starts the scheduled client donation reminder.
type DonationBroadcastJob struct {
	tgbotService service.Tgbot
}

func NewDonationBroadcastJob() *DonationBroadcastJob {
	return new(DonationBroadcastJob)
}

func (j *DonationBroadcastJob) Run() {
	if !j.tgbotService.IsDonationBroadcastDue() {
		return
	}
	if !j.tgbotService.StartDonationBroadcast(0) {
		logger.Warning("Donation broadcast skipped because another broadcast is still running")
	}
}
