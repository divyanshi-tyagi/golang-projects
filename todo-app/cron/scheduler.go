package cron

import (
	"log"
	"time"
	"todo-app/models"

	"github.com/robfig/cron/v3"

	"gorm.io/gorm"
)

func StartScheduler(db *gorm.DB) {
	c := cron.New()

	//run every 30 seconds
	c.AddFunc("@every 30s", func() {
		log.Println("[CRON] Checking pending todods...")
		result := db.Model(&models.Todo{}).
			Where("completed = ? AND created_at <= ?", false, time.Now().Add(-30*time.Second)).
			Update("completed", true)
		if result.Error != nil {
			log.Println("[CRON] Error:", result.Error)
			return
		}
		log.Println("[CRON] %d todo(s) marked as completed\n", result.RowsAffected)
	})
	c.Start()
	log.Println("[CRON] Scheduler started")
}
