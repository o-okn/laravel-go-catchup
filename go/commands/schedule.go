package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Command("tasks:remind-due").DailyAt("08:00").OnOneRunner()
	s.Command("reports:weekly").WeeklyOn(time.Monday, "08:00").OnOneRunner()

	s.Command("workflow:recover").EveryFiveMinutes().OnOneRunner()
	s.Command("workflow:prune").Daily().OnOneRunner()
}
