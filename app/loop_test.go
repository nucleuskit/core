package app

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunEveryRunsImmediatelyAndStopsOnError(t *testing.T) {
	expected := errors.New("stop")
	calls := 0
	err := RunEvery(context.Background(), time.Hour, func(context.Context) error {
		calls++
		return expected
	})
	if !errors.Is(err, expected) {
		t.Fatalf("expected stop error, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected immediate call, got %d", calls)
	}
}

func TestRunEveryStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	err := RunEvery(ctx, time.Hour, func(context.Context) error {
		calls++
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected immediate call, got %d", calls)
	}
}
