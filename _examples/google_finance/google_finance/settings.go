package google_finance

import (
	"os"

	"github.com/kumo-group/hawk/pkg/builtin/pipelines/json"
	"github.com/kumo-group/hawk/pkg/engine"
	"github.com/kumo-group/hawk/pkg/middlewaremanager"
)

var MIDDLEWARES = []middlewaremanager.Middleware{}

var export2Json = json.New[*Record](json.Options{
	Filename:  "itstimeitsnowornever.json",
	Immediate: true,
})

var PIPELINES = []engine.IPipeline[*Record]{
	export2Json,
}

func init() {
	os.Setenv("GOS_LOG_LEVEL", "DEBUG")
}
