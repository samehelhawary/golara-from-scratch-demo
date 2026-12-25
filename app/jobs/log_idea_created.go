package jobs

import (
	"context"

	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/queue"
)

func init() { queue.Register[LogIdeaCreated]("jobs.LogIdeaCreated") }

// LogIdeaCreated is a queued job: dispatch it with
// bus.Dispatch(ctx, jobs.LogIdeaCreated{}). Its exported fields are
// stored in the job's payload.
type LogIdeaCreated struct {
	IdeaID int64
}

// Handle executes the job.
func (j LogIdeaCreated) Handle(ctx context.Context) error {
	log.Info(ctx, "idea created", "id", j.IdeaID)
	return nil
}
