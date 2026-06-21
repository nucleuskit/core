package app

import (
	"context"
	"errors"
	"os"
	"reflect"
	"syscall"
	"testing"
	"time"
)

type recordingComponent struct {
	name      string
	events    *[]string
	startErr  error
	stopErr   error
	onStart   func(context.Context) error
	onStop    func(context.Context) error
	startedCh chan struct{}
}

func (c *recordingComponent) Start(ctx context.Context) error {
	if c.events != nil {
		*c.events = append(*c.events, "start:"+c.name)
	}
	if c.startedCh != nil {
		close(c.startedCh)
	}
	if c.onStart != nil {
		return c.onStart(ctx)
	}
	return c.startErr
}

func (c *recordingComponent) Stop(ctx context.Context) error {
	if c.events != nil {
		*c.events = append(*c.events, "stop:"+c.name)
	}
	if c.onStop != nil {
		return c.onStop(ctx)
	}
	return c.stopErr
}

func TestAppStartStopsStartedComponentsWhenLaterStartFails(t *testing.T) {
	startErr := errors.New("listener failed")
	var events []string
	app := New("svc",
		WithComponent(&recordingComponent{name: "one", events: &events}),
		WithComponent(&recordingComponent{name: "two", events: &events, startErr: startErr}),
		WithComponent(&recordingComponent{name: "three", events: &events}),
	)

	err := app.Start(context.Background())

	if !errors.Is(err, startErr) {
		t.Fatalf("expected start error, got %v", err)
	}
	want := []string{"start:one", "start:two", "stop:one"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("unexpected lifecycle events: %#v", events)
	}
}

func TestAppStopStopsAllComponentsInReverseOrderAndJoinsErrors(t *testing.T) {
	firstErr := errors.New("first stop failed")
	secondErr := errors.New("second stop failed")
	var events []string
	app := New("svc",
		WithComponent(&recordingComponent{name: "one", events: &events, stopErr: firstErr}),
		WithComponent(&recordingComponent{name: "two", events: &events, stopErr: secondErr}),
	)

	err := app.Stop(context.Background())

	if !errors.Is(err, firstErr) || !errors.Is(err, secondErr) {
		t.Fatalf("expected joined stop errors, got %v", err)
	}
	want := []string{"stop:two", "stop:one"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("unexpected stop order: %#v", events)
	}
}

func TestRunUsesConfiguredStopTimeout(t *testing.T) {
	started := make(chan struct{})
	app := New("svc",
		WithSignals(),
		WithStopTimeout(20*time.Millisecond),
		WithComponent(&recordingComponent{
			name:      "blocking",
			startedCh: started,
			onStop: func(ctx context.Context) error {
				<-ctx.Done()
				return ctx.Err()
			},
		}),
	)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- Run(ctx, app)
	}()

	<-started
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected stop timeout, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("expected Run to return after configured stop timeout")
	}
}

func TestRunWaitsDrainTimeoutBeforeStopping(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan time.Time, 1)
	app := New("svc",
		WithSignals(),
		WithDrainTimeout(20*time.Millisecond),
		WithComponent(&recordingComponent{
			name:      "component",
			startedCh: started,
			onStop: func(context.Context) error {
				stopped <- time.Now()
				return nil
			},
		}),
	)
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- Run(ctx, app)
	}()

	<-started
	cancelAt := time.Now()
	cancel()

	select {
	case stopAt := <-stopped:
		if stopAt.Sub(cancelAt) < 15*time.Millisecond {
			t.Fatalf("expected drain timeout before stop, got %s", stopAt.Sub(cancelAt))
		}
	case <-time.After(time.Second):
		t.Fatal("expected component stop after drain")
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestWithSignalsCopiesConfiguredSignals(t *testing.T) {
	signals := []os.Signal{syscall.SIGHUP}
	app := New("svc", WithSignals(signals...))
	signals[0] = syscall.SIGTERM

	got := app.Signals()
	if len(got) != 1 || got[0] != syscall.SIGHUP {
		t.Fatalf("expected configured signal copy, got %#v", got)
	}

	got[0] = syscall.SIGTERM
	if again := app.Signals(); len(again) != 1 || again[0] != syscall.SIGHUP {
		t.Fatalf("signals accessor exposed mutable internal slice: %#v", again)
	}
}
