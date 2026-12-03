package executor

import (
	"net/http"

	"github.com/kumo-group/hawk/pkg/core"
)

type IExecutorAdapter interface {
	Do(core.IResponseWriter, *http.Request) error
}
