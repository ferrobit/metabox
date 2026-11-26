package sequence

import (
	"slices"
	"syscall"
)

func (self *database) lockWrite() {
	self.locker.Lock()
	// NOTE: Prefetchers use files without the database lock, so writers wait for them.
	self.prefetchers.Wait()
}

func (self *database) prefetchNext(index int) {
	next, count := index+1, self.config.Prefetch
	if count <= 0 || next >= len(self.files) {
		return
	}
	end := min(next+count, len(self.files))
	// NOTE: Files up to the last prefetched one inside the window were prefetched already.
	if last := self.prefetched.Load(); last >= self.files[next].name &&
		last <= self.files[end-1].name {
		for next < end && self.files[next].name <= last {
			next++
		}
	}
	if next == end {
		return
	}
	self.prefetched.Store(self.files[end-1].name)
	for position := next; position < end; position++ {
		if file := &self.files[position]; !file.packed {
			// NOTE: The hint is advisory; a failed madvise only loses the read-ahead.
			_ = syscall.Madvise(file.data[:file.offset+file.count*self.config.RecordSize],
				syscall.MADV_WILLNEED)
		} else if self.config.CacheFiles > count {
			self.prefetchPacked(file)
		}
	}
}

func (self *database) prefetchPacked(file *dataFile) {
	self.cache.Lock()
	defer self.cache.Unlock()
	if file.data != nil || slices.Contains(self.loading, file.name) {
		return
	}
	packer := self.getPacker()
	data, packed := self.takeBuffer(), []byte(nil)
	if length := len(packer.prefetch); length != 0 {
		packed, packer.prefetch = packer.prefetch[length-1], packer.prefetch[:length-1]
	}
	self.loading = append(self.loading, file.name)
	self.prefetchers.Go(func() {
		// NOTE: Decoding runs without the cache lock so readers keep using loaded files.
		err := self.unpackRecords(file, &packed, data)
		self.cache.Lock()
		defer self.cache.Unlock()
		packer.prefetch = append(packer.prefetch, packed)
		self.loading = slices.DeleteFunc(self.loading, func(name uint64) bool {
			return name == file.name
		})
		if err != nil || file.data != nil {
			self.putBuffer(data)
		} else {
			packer.clock++
			file.data, file.used = data, packer.clock
			_ = self.trimCache()
		}
		self.loaded.Broadcast()
	})
}

func (self *database) waitLoading(file *dataFile) {
	for slices.Contains(self.loading, file.name) {
		self.loaded.Wait()
	}
}
