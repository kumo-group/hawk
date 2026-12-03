package worker

import "github.com/kumo-group/hawk/pkg/core"

type IExecutor interface {
	Execute(req *core.Request, res core.IResponseWriter) error
}
