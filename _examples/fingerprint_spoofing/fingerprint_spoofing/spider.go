package fingerprint_spoofing

import (
	"context"
	"fmt"

	"github.com/kumo-group/hawk/pkg/builtin/middlewares"
	"github.com/kumo-group/hawk/pkg/core"
)

// open is auto-called by hawk during engine startup
func (s *Spider) Open(ctx context.Context) {
	ctx = middlewares.WithAzureTLSOptions(ctx, &middlewares.AzureTLSOptions{
		Browser: middlewares.BrowserFirefox,
		Proxy:   "http://user:pass@myproxy.com:8080",
	})
	req := s.Request(ctx).Url("https://tls.peet.ws/api/all")
	s.Parse(req, s.parse)
}

func (s *Spider) Close(ctx context.Context) {
}

func (s *Spider) parse(ctx context.Context, resp core.IResponseReader) {
	fmt.Printf("status: %d\n", resp.StatusCode())

	fmt.Println(string(resp.Bytes()))
}
