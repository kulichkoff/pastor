package hashsvc

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestSlugUniqueness verifies that out of a large batch, zero duplicates occur.
func TestSlugUniqueness(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	numSlugs := 100000
	sp := NewSlugPool(ctx, 5000)

	uniqueSlugs := make(map[string]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup

	workers := 10
	slugsPerWorker := numSlugs / workers

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < slugsPerWorker; i++ {
				slug := sp.Pull()

				mu.Lock()
				if uniqueSlugs[slug] {
					t.Errorf("Collision detected! Slug %s generated twice", slug)
				}
				uniqueSlugs[slug] = true
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, numSlugs, len(uniqueSlugs), "Should have collected exactly the total requested unique slugs")
}

// BenchmarkSlugPoolPull measures the speed of pulling pre-generated slugs.
func BenchmarkSlugPoolPull(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize a large enough pool so the generator keeps up during the benchmark
	sp := NewSlugPool(ctx, 10000)

	// Reset timer to exclude the time spent initializing the pool
	b.ResetTimer()

	// b.N is dynamically adjusted by Go to run the loop enough times to get a stable average
	for i := 0; i < b.N; i++ {
		_ = sp.Pull()
	}
}

// BenchmarkSlugPoolParallel measures how the pool scales across multiple CPU cores.
func BenchmarkSlugPoolParallel(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sp := NewSlugPool(ctx, 50000)

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = sp.Pull()
		}
	})
}
