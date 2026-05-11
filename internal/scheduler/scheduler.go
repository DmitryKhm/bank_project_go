package scheduler

import (
	"bank-api/internal/services"
	"context"
	"time"
)

func Start(ctx context.Context, svc *services.Service, intervalHours int) {
	if intervalHours <= 0 {
		intervalHours = 12
	}
	ticker := time.NewTicker(time.Duration(intervalHours) * time.Hour)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := svc.ProcessDuePayments(context.Background())
				if err != nil {
					svc.Log.Errorf("payment scheduler error: %v", err)
				} else {
					svc.Log.Infof("payment scheduler processed %d payments", n)
				}
			}
		}
	}()
}
