package web

import (
	"fmt"
	"math"
	"net"
	"runtime/debug"

	"github.com/bitxeno/atvloadly/internal/app"
	"github.com/bitxeno/atvloadly/internal/log"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Run listens on the configured TCP address and serves the web app.
func Run(addr string, port int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", addr, port))
	if err != nil {
		return err
	}
	defer func() { _ = ln.Close() }()
	server := newServer()
	setup(server)

	if err := server.Listener(ln); err != nil {
		log.Error(err.Error())
		return err
	}
	return nil
}

// newServer returns the Fiber app the web service runs on.
//
// BodyLimit lifts Fiber's 4 MiB request cap so an IPA of any size is accepted.
// StreamRequestBody is left off on purpose: fasthttp pre-parses a multipart
// body of known length into a temporary file before the handler runs, so the
// handler streams that file to its destination instead of holding the IPA in
// memory. Staging the body in TMPDIR costs one extra write per upload; the
// Docker image points TMPDIR at the data volume so the file is renamed rather
// than copied onto it.
func newServer() *fiber.App {
	return fiber.New(fiber.Config{
		BodyLimit: math.MaxInt,
	})
}

func setup(server *fiber.App) {

	// set fiber web server access log
	server.Use(logger.New())
	accessWriter := log.CreateRollingLogFile(app.Config.Log.AccessLog)
	if accessWriter != nil {
		server.Use(logger.New(logger.Config{
			Output: accessWriter,
		}))
		log.Infof("Web access log file path: %s", app.Config.Log.AccessLog)
	}

	// A panicking handler answers 500 instead of stopping the server. Recover
	// runs inside the access loggers so they record the 500.
	server.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx, e any) {
			log.Errorf("panic in %s %s: %v\n%s", c.Method(), c.Path(), e, debug.Stack())
		},
	}))

	route(server)
}
