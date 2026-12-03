package app

import (
	"time"

	"go.uber.org/zap"

	"empsec/internal/config"
	"empsec/internal/database"
)

// startProcessDetailRetention purges expired process_details rows on startup and
// then hourly. Retention is opt-in: 0 (the default) keeps the previous behaviour.
func startProcessDetailRetention(db *database.DB, cfg *config.Config, logger *zap.Logger) {
	if db == nil || cfg == nil || cfg.Database.ProcessDetailRetentionDays <= 0 {
		return
	}
	purge := func() {
		cutoff := time.Now().AddDate(0, 0, -cfg.Database.ProcessDetailRetentionDays)
		n, err := db.PurgeProcessDetailsBefore(cutoff)
		if err != nil {
			if logger != nil {
				logger.Warn("清理过期执行轨迹失败", zap.Error(err))
			}
			return
		}
		if n > 0 && logger != nil {
			logger.Info("已清理过期执行轨迹", zap.Int64("deleted", n), zap.Int("retention_days", cfg.Database.ProcessDetailRetentionDays))
		}
	}
	purge()
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			purge()
		}
	}()
}
