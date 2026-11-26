//go:build !linux

package sequence

func dropCache(path string) error {
	// NOTE: Without a page cache drop the benchmark measures warm reads.
	return nil
}
