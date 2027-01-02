package transfermanager

import (
	"context"
	"fmt"
)

type bytesBufferPool interface {
	Get(context.Context) ([]byte, error)
	Put([]byte)
	Close()
}

// defaultSlicePool limits the number of outstanding part buffers with a
// permit channel, but allocates the buffers themselves on demand. Buffers
// are returned to an idle free list before their permit is released, so
// peak memory tracks actual concurrent part activity rather than the
// permit ceiling.
type defaultSlicePool struct {
	permits   chan struct{}
	idle      chan []byte
	sliceSize int64
}

func newDefaultSlicePool(sliceSize int64, capacity int) *defaultSlicePool {
	p := &defaultSlicePool{
		permits:   make(chan struct{}, capacity),
		idle:      make(chan []byte, capacity),
		sliceSize: sliceSize,
	}

	for range capacity {
		p.permits <- struct{}{}
	}

	return p
}

var errZeroCapacity = fmt.Errorf("get called on zero capacity pool")

func (p *defaultSlicePool) Get(ctx context.Context) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Take a permit before allocating or reusing a buffer.
	select {
	case _, ok := <-p.permits:
		if !ok {
			return nil, errZeroCapacity
		}
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Reuse an idle buffer if one is available, otherwise allocate on demand.
	select {
	case bs := <-p.idle:
		return bs, nil
	default:
	}
	return make([]byte, p.sliceSize), nil
}

func (p *defaultSlicePool) Put(bs []byte) {
	// Return the buffer before releasing the permit. The idle list never
	// overflows because the permit count bounds outstanding buffers.
	p.idle <- bs
	p.permits <- struct{}{}
}

func (p *defaultSlicePool) Close() {
	close(p.permits)
	for range p.permits {
		// drain channel
	}
	close(p.idle)
	for range p.idle {
		// drain channel
	}
	p.permits = nil
	p.idle = nil
}
