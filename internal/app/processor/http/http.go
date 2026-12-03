package rprocessor

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/Dopesonic/order-service/internal/app/config/section"
	rhandler "github.com/Dopesonic/order-service/internal/app/handler/http"
	"github.com/Dopesonic/order-service/internal/app/processor"
	"github.com/Dopesonic/order-service/internal/app/util"
	"github.com/Dopesonic/order-service/internal/pkg/http/httph"
	"github.com/Dopesonic/order-service/internal/pkg/http/mzerolog"
)

type httpProc struct {
	server http.Server
	addr   string
}

func NewHTTP(
	otelServiceName string,
	hHealth rhandler.Health,
	hOrder rhandler.Order,
	cfg section.ProcessorWebServer,
) processor.Processor {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	if otelServiceName != "" {
		router.Use(otelgin.Middleware(
			otelServiceName,
			otelgin.WithFilter(func(r *http.Request) bool {
				return !util.IsFilteredHttpRoute(r)
			}),
		))
	}
	router.Use(
		adaptRequestMiddleware(httph.NewErrorMiddleware()),
		mzerolog.NewMiddleware(
			mzerolog.WithSkipper(util.IsFilteredHttpRoute),
		),
		gin.Recovery(),
	)

	router.NoRoute(handleNotFound)

	vGenericRegHealthCheck(router, hHealth)
	vGenericRegProf(router)

	if hOrder != nil {
		v1 := router.Group("/v1")
		v1RegOrderHandler(v1, hOrder)
	}

	for _, route := range router.Routes() {
		log.Info().
			Str("methods", route.Method).
			Str("path", route.Path).
			Msg("Route registered")
	}

	p := httpProc{addr: fmt.Sprintf(":%d", cfg.ListenPort)}
	p.server.Handler = router

	return &p
}

func (p *httpProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	var lc net.ListenConfig

	listener, err := lc.Listen(ctx, "tcp", p.addr)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to listen HTTP")
		return
	}

	log.Info().Str("listen_address", p.addr).Msg("Listening of TCP addr for HTTP server has been started")

	go p.serve(listener)

	processor.WatchForShutdown(ctx, wg, processor.CloserFunc(listener.Close))

	processor.WatchForShutdown(ctx, wg, processor.NewCloserContextFunc(
		p.server.Shutdown,
		context.Background(),
		5*time.Second,
	))
}

func (p *httpProc) serve(l net.Listener) {
	_ = p.server.Serve(l)
}

func adaptRequestMiddleware(m httph.Middleware) gin.HandlerFunc {
	return func(c *gin.Context) {
		innerHandler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			c.Request = r
			c.Next()
		})

		wrappedHandler := m(innerHandler)
		wrappedHandler.ServeHTTP(c.Writer, c.Request)
	}
}
