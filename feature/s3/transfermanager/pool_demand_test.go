package transfermanager

import (
	"context"
	"testing"
	"time"
)

func TestDefaultSlicePoolAllocatesOnDemand(t *testing.T) {
	const (
		sliceSize = int64(1024)
		capacity  = 2
	)

	p := newDefaultSlicePool(sliceSize, capacity)
	defer p.Close()

	ctx := context.Background()
	for range capacity {
		bs, err := p.Get(ctx)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if int64(len(bs)) != sliceSize {
			t.Errorf("expected buffer of %d bytes, got %d", sliceSize, len(bs))
		}
	}
}

func TestDefaultSlicePoolReusesIdleBuffer(t *testing.T) {
	p := newDefaultSlicePool(1024, 2)
	defer p.Close()

	ctx := context.Background()

	first, err := p.Get(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	p.Put(first)

	second, err := p.Get(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer p.Put(second)

	if &first[0] != &second[0] {
		t.Error("expected the idle buffer to be reused")
	}
}

func TestDefaultSlicePoolBlocksAtCapacity(t *testing.T) {
	p := newDefaultSlicePool(1024, 1)
	defer p.Close()

	ctx := context.Background()
	if _, err := p.Get(ctx); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	blockedCtx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	if _, err := p.Get(blockedCtx); err == nil {
		t.Fatal("expected Get to block at capacity, got nil error")
	}
}

func TestDefaultSlicePoolGetAfterClose(t *testing.T) {
	p := newDefaultSlicePool(1024, 1)
	p.Close()

	if _, err := p.Get(context.Background()); err != errZeroCapacity {
		t.Fatalf("expected %v, got %v", errZeroCapacity, err)
	}
}