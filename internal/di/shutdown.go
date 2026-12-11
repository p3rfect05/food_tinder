package di

import (
	"context"
	"sync"
)

func (d *DI) Shutdown(ctx context.Context) {
	var wg sync.WaitGroup

	sdFunc := []func(){
		func() {
			defer wg.Done()

			if d.pgConn != nil {
				d.pgConn.Close()
			}
		},
	}

	wg.Add(len(sdFunc))

	for _, f := range sdFunc {
		go f()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		d.Logger().Warn("di shutdown timed out")
	}
}
