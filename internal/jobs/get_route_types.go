package jobs

import (
	"context"
	"myStop/internal/database"

	"github.com/adhocore/gronx"
)

type JobQueue struct {
	jobName    string
	jobHandler func(context.Context) error
	// schedule in cron style. example: "* * * * *"
	schedule   string
	cronParser *gronx.Gronx

	querier *database.Queries

	// numWorkers limit number of jobs running at the same time
	numWorkers int
	// workerChan is used to receive job name and trigger it
	workerChan chan (string)
}

func NewJobQueue(dbQuerier *database.Queries) *JobQueue {
	return &JobQueue{
		querier: dbQuerier,
	}
}

// TODO: Implement function that ticks every minute
// TODO: Implement caller for Jobs that are due
