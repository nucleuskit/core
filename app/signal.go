package app

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Run(ctx context.Context, app *App) error {
	if app == nil {
		return errors.New("app is required")
	}
	ctx, stopSignal := notifyContext(ctx, app.Signals())
	defer stopSignal()

	if err := app.Start(ctx); err != nil {
		return err
	}
	<-ctx.Done()
	waitDrain(app.DrainTimeout())
	stopCtx, cancel := app.stopContext()
	defer cancel()
	return app.Stop(stopCtx)
}

func WithSignals(signals ...os.Signal) Option {
	copied := append([]os.Signal(nil), signals...)
	return func(app *App) {
		app.signals = append([]os.Signal(nil), copied...)
		app.signalsConfigured = true
	}
}

func (a *App) Signals() []os.Signal {
	if a == nil {
		return defaultSignals()
	}
	return append([]os.Signal(nil), a.signalsForRun()...)
}

func (a *App) signalsForRun() []os.Signal {
	if a.signalsConfigured {
		return append([]os.Signal(nil), a.signals...)
	}
	return defaultSignals()
}

func defaultSignals() []os.Signal {
	return []os.Signal{os.Interrupt, syscall.SIGTERM}
}

func notifyContext(ctx context.Context, signals []os.Signal) (context.Context, context.CancelFunc) {
	if len(signals) == 0 {
		return context.WithCancel(ctx)
	}
	return signal.NotifyContext(ctx, signals...)
}

func (a *App) stopContext() (context.Context, context.CancelFunc) {
	if timeout := a.StopTimeout(); timeout > 0 {
		return context.WithTimeout(context.Background(), timeout)
	}
	return context.Background(), func() {}
}

func waitDrain(timeout time.Duration) {
	if timeout <= 0 {
		return
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	<-timer.C
}
