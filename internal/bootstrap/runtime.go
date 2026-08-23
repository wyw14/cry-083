package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-083/internal/config"
	transport "github.com/wyw14/cry-083/internal/transport/http"
	"go.uber.org/zap"
)

type serviceProcess struct {
	lifetime context.Context
	stop     context.CancelFunc
	settings config.Config
	app      *App
	server   *http.Server
}

func Execute() int {
	process, exitCode := prepareProcess()
	if exitCode != 0 {
		return exitCode
	}
	defer process.close()

	process.app.Worker.RunInBackground(process.lifetime)
	listener := make(chan error, 1)
	go process.listen(listener)
	return process.await(listener)
}

func prepareProcess() (*serviceProcess, int) {
	settings, err := config.Load()
	if err != nil {
		return nil, 2
	}
	lifetime, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	app, err := Build(lifetime, settings)
	if err != nil {
		stop()
		return nil, 3
	}
	server := &http.Server{
		Addr:              settings.HTTPAddress,
		Handler:           transport.NewRouter(app.Services, app.Logger, settings.AllowedOrigin, settings.RateLimitPerMin),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
	}
	return &serviceProcess{lifetime: lifetime, stop: stop, settings: settings, app: app, server: server}, 0
}

func (process *serviceProcess) listen(result chan<- error) {
	process.app.Logger.Info("quality API accepting requests", zap.String("listen", process.settings.HTTPAddress))
	result <- process.server.ListenAndServe()
}

func (process *serviceProcess) await(listener <-chan error) int {
	select {
	case err := <-listener:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			process.app.Logger.Error("quality API listener failed", zap.Error(err))
			return 4
		}
		return 0
	case <-process.lifetime.Done():
		return process.drain()
	}
}

func (process *serviceProcess) drain() int {
	deadline, cancel := context.WithTimeout(context.Background(), process.settings.ShutdownTimeout)
	defer cancel()
	if err := process.server.Shutdown(deadline); err != nil {
		process.app.Logger.Error("quality API drain exceeded deadline", zap.Error(err))
		return 5
	}
	return 0
}

func (process *serviceProcess) close() {
	process.stop()
	process.app.Close()
}
