package scheduler

import (
	"context"

	"github.com/kumo-group/hawk/pkg/engine"
)

type ITaskQueue interface {
	Push(context.Context, QueuedTask) error
	Pull(context.Context) (QueuedTask, engine.TaskHandle, error)
	Ack(context.Context, engine.TaskHandle) error
	Nack(context.Context, engine.TaskHandle) error
}
