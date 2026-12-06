package catalog

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/market/quote"
)

type importBuffer struct {
	ticks []quote.Tick
	rates []quote.MqlRate
	slice series.Slice
}

type importRing struct {
	free chan *importBuffer
}

type importPipe struct {
	ring     *importRing
	name     string
	database series.Database
	freeFunc series.FreeFunc
	full     chan *importBuffer
	done     chan struct{}
	failure  atomic.Pointer[error]
	reported bool
}

func makeImportRing() *importRing {
	result := &importRing{free: make(chan *importBuffer, ImportBuffers)}
	for range ImportBuffers {
		result.free <- &importBuffer{ticks: make([]quote.Tick, ImportBatch),
			rates: make([]quote.MqlRate, ImportBatch)}
	}
	return result
}

func (self *importBuffer) records(recordSize, count int) series.Slice {
	if recordSize == RateSize {
		return series.MakeSlice(self.rates[:count])
	}
	return series.MakeSlice(self.ticks[:count])
}

func (self *importRing) take(ctx context.Context) (*importBuffer, error) {
	select {
	case buffer := <-self.free:
		return buffer, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (self *importRing) release(buffer *importBuffer) {
	buffer.slice = series.Slice{}
	self.free <- buffer
}

func startImportPipe(ring *importRing, name string, database series.Database,
	freeFunc series.FreeFunc) *importPipe {
	result := &importPipe{ring: ring, name: name, database: database, freeFunc: freeFunc,
		full: make(chan *importBuffer, ImportBuffers), done: make(chan struct{})}
	go result.run()
	return result
}

func (self *importPipe) run() {
	defer close(self.done)
	for buffer := range self.full {
		if self.failure.Load() == nil {
			if err := self.database.Write(buffer.slice); err != nil {
				err = fmt.Errorf("failed to write records into '%v': %w", self.name, err)
				self.failure.Store(&err)
			}
		}
		self.ring.release(buffer)
	}
}

func (self *importPipe) send(buffer *importBuffer, slice series.Slice) error {
	buffer.slice = slice
	self.full <- buffer
	return self.err()
}

func (self *importPipe) err() error {
	if failure := self.failure.Load(); failure != nil {
		return *failure
	}
	return nil
}

func (self *importPipe) close() error {
	close(self.full)
	<-self.done
	self.freeFunc()
	return self.err()
}
