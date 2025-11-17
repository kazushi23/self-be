package cronjob

import (
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

var _cj *cron.Cron

func init() {
	loc, err := time.LoadLocation("Asia/Singapore") // Load Singapore timezone (UTC+8)
	if err != nil {
		log.Fatal("Failed to load timezone:", err)
	}

	// Initialize cron with the Singapore timezone
	_cj = cron.New(cron.WithLocation(loc))
	_cj.Start()
	fmt.Println("CRON INIT.....", _cj)
}

func GetCJ() *cron.Cron {
	return _cj
}

func StopCJ() {
	_cj.Stop()
}
