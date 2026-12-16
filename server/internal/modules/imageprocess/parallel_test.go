package imageprocess

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestParallelImageOverlap(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	started, release := make(chan struct{}), make(chan struct{})
	data, err := parallelImage(ctx, func(ctx context.Context) error {
		close(started)
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}, func(ctx context.Context) ([]byte, error) {
		select {
		case <-started:
			close(release)
			return []byte("png"), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
	if err != nil || string(data) != "png" {
		t.Fatal(err)
	}
}

func TestParallelImageFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	failed := errors.New("failed")
	data, err := parallelImage(ctx, func(context.Context) error { return failed }, func(ctx context.Context) ([]byte, error) { <-ctx.Done(); return []byte("discard"), ctx.Err() })
	if data != nil || err != failed {
		t.Fatal(err)
	}
	data, err = parallelImage(ctx, func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, func(context.Context) ([]byte, error) { return nil, failed })
	if data != nil || err != failed {
		t.Fatal(err)
	}
}
