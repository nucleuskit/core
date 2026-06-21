package app

import (
	"context"
	"errors"
	"os"
	"time"
)

type Component interface {
	Start(context.Context) error
	Stop(context.Context) error
}

type Server = Component

type App struct {
	name              string
	components        []Component
	hooks             Hooks
	drainTimeout      time.Duration
	stopTimeout       time.Duration
	signals           []os.Signal
	signalsConfigured bool
}

type Option func(*App)

func New(name string, options ...Option) *App {
	app := &App{name: name}
	for _, option := range options {
		option(app)
	}
	return app
}

func WithComponent(component Component) Option {
	return func(app *App) {
		app.components = append(app.components, component)
	}
}

func WithComponents(components ...Component) Option {
	return func(app *App) {
		app.components = append(app.components, components...)
	}
}

func WithServer(server Server) Option {
	return WithComponent(server)
}

func WithServers(servers ...Server) Option {
	components := make([]Component, 0, len(servers))
	for _, server := range servers {
		components = append(components, server)
	}
	return WithComponents(components...)
}

func WithHooks(hooks Hooks) Option {
	return func(app *App) {
		app.hooks = hooks
	}
}

func WithStopTimeout(timeout time.Duration) Option {
	return func(app *App) {
		if timeout < 0 {
			timeout = 0
		}
		app.stopTimeout = timeout
	}
}

func WithDrainTimeout(timeout time.Duration) Option {
	return func(app *App) {
		if timeout < 0 {
			timeout = 0
		}
		app.drainTimeout = timeout
	}
}

func (a *App) Name() string {
	if a == nil {
		return ""
	}
	return a.name
}

func (a *App) DrainTimeout() time.Duration {
	if a == nil {
		return 0
	}
	return a.drainTimeout
}

func (a *App) StopTimeout() time.Duration {
	if a == nil {
		return 0
	}
	return a.stopTimeout
}

func (a *App) Start(ctx context.Context) error {
	if a == nil {
		return errors.New("app is required")
	}
	if a.name == "" {
		return errors.New("app name is required")
	}
	if err := runHooks(ctx, a.hooks.BeforeStart); err != nil {
		return err
	}
	started := make([]Component, 0, len(a.components))
	for _, component := range a.components {
		if component == nil {
			continue
		}
		if err := component.Start(ctx); err != nil {
			return errors.Join(err, stopComponents(ctx, started))
		}
		started = append(started, component)
	}
	if err := runHooks(ctx, a.hooks.AfterStart); err != nil {
		return errors.Join(err, stopComponents(ctx, started))
	}
	return nil
}

func (a *App) Stop(ctx context.Context) error {
	if a == nil {
		return errors.New("app is required")
	}
	var errs []error
	if err := runHooks(ctx, a.hooks.BeforeStop); err != nil {
		errs = append(errs, err)
	}
	if err := stopComponents(ctx, a.components); err != nil {
		errs = append(errs, err)
	}
	if err := runHooks(ctx, a.hooks.AfterStop); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func runHooks(ctx context.Context, hooks []Hook) error {
	for _, hook := range hooks {
		if hook == nil {
			continue
		}
		if err := hook(ctx); err != nil {
			return err
		}
	}
	return nil
}

func stopComponents(ctx context.Context, components []Component) error {
	var errs []error
	for i := len(components) - 1; i >= 0; i-- {
		if components[i] == nil {
			continue
		}
		if err := components[i].Stop(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
