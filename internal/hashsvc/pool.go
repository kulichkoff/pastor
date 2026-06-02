package hashsvc

import "context"

// SlugPool coordinates the memory allocation and async filling of unique hashes.
type SlugPool struct {
	ctx      context.Context
	poolChan chan string
}

func NewSlugPool(ctx context.Context, bufferSize int) *SlugPool {
	sp := &SlugPool{
		ctx:      ctx,
		poolChan: make(chan string, bufferSize),
	}

	go sp.generator()

	return sp
}

func (sp *SlugPool) generator() {
	for {
		slug := RandomBase62()
		select {
		case <-sp.ctx.Done():
			return
		case sp.poolChan <- slug: // Push to the channel or wait
			// pass
		}
	}
}

// Pull returns a pre-generated slug.
func (sp *SlugPool) Pull() string {
	return <-sp.poolChan
}
