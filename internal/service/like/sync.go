package like

import (
	"blok/pkg/logger"
	"context"
	"time"
)

func StartSyncScheduler(ctx context.Context, log logger.Logger, countService *CountService) {
	ticker := time.NewTicker(1 * time.Minute)

	go func() {
		for {
			select {
			case <-ticker.C:
				log.Info("Starting like count sync to database")

				if err := countService.SyncVideoLikesToDB(ctx); err != nil {
					log.Error("Failed to sync video likes")
				}

				if err := countService.SyncPhotoLikesToDB(ctx); err != nil {
					log.Error("Failed to sync photo likes")
				}

				log.Info("Like count sync completed")

			case <-ctx.Done():
				ticker.Stop()
				log.Info("Like count sync stopped")
				return
			}
		}
	}()
}
