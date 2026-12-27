package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("feed:generate-document").Hourly().WithoutOverlapping()
	s.Command("visitor:aggregate").EveryFiveMinutes().WithoutOverlapping()
}
