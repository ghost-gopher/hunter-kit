package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

const (
	ExitSuccess int = iota
	ExitError
)

type RunnerFunction func(ctx context.Context) error

type Settings struct {
	ProcessFilePath string
	RunnerFunction  RunnerFunction
}

type daemon struct {
	writer   io.Writer
	pcs      *process
	graceful bool
	cancel   context.CancelFunc
}

func build(stg *Settings) *daemon {
	return &daemon{
		writer: os.Stdout,
		pcs: &process{
			id:   os.Getpid(),
			path: stg.ProcessFilePath,
		},
		graceful: false,
	}
}

func (d *daemon) exit(msg string, code int) {
	_, _ = fmt.Fprintf(d.writer, "hunter-kit --> %s\n", msg)
	os.Exit(code)
}

func (d *daemon) listener(_ context.Context, cnl chan os.Signal) {

	for sig := range cnl {
		if sig == syscall.SIGQUIT {
			d.exit(fmt.Sprintf("immediate exit on SIGQUIT (%s)", sig), ExitError)
		}

		if !d.graceful {
			d.graceful = true
			d.cancel()
			continue
		}

		d.exit(fmt.Sprintf("force exit on second signal %s", sig), ExitError)
	}
}

func (d *daemon) cleanup() {
	if err := d.pcs.remove(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to remove pid file: %v\n", err)
	}
}

func Start(stg *Settings) {
	dmn := build(stg)

	if err := dmn.pcs.create(); err != nil {
		if errors.Is(err, ErrorRunning) {
			pid, _ := dmn.pcs.read()
			dmn.exit(fmt.Sprintf("already running (pid %d): %v", pid, err), ExitError)
		}

		dmn.exit(fmt.Sprintf("pid file error: %v", err), ExitError)
	}

	defer dmn.cleanup()

	ctx := context.Background()
	ctx, dmn.cancel = context.WithCancel(ctx)

	cnl := make(chan os.Signal, 1)
	signal.Notify(cnl, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)

	go dmn.listener(ctx, cnl)

	if err := stg.RunnerFunction(ctx); err != nil && !errors.Is(err, context.Canceled) {
		dmn.exit(fmt.Sprintf("application error: %v", err), ExitError)
	}

	dmn.exit("shutdown complete", ExitSuccess)
}
