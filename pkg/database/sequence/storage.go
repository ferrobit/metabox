package sequence

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/klauspost/compress/zstd"
)

type packer struct {
	encoder *zstd.Encoder
	decoder *zstd.Decoder
	buffers [][]byte
	packed  []byte
	plain   []byte
	loaded  int
	clock   uint64
}

const (
	CompressionNone         = "none"
	CompressionZstd         = "zstd"
	DefaultCacheFiles       = 16
	DefaultCompressionDelay = 5 * time.Second
	LevelBest               = "best"
	LevelBetter             = "better"
	LevelDefault            = "default"
	LevelFastest            = "fastest"
	PackedHeaderSize        = 5 * KeySize
	PackedMagic             = uint64(0x7a71657378626f6d) // NOTE: Bytes "mobxseqz" on little-endian.
)

func encoderLevel(level string) (zstd.EncoderLevel, error) {
	switch level {
	case "", LevelFastest:
		return zstd.SpeedFastest, nil
	case LevelDefault:
		return zstd.SpeedDefault, nil
	case LevelBetter:
		return zstd.SpeedBetterCompression, nil
	case LevelBest:
		return zstd.SpeedBestCompression, nil
	}
	return 0, fmt.Errorf("unsupported compression level '%v'", level)
}

func resizeBuffer(buffer []byte, size int) []byte {
	if cap(buffer) < size {
		return make([]byte, size)
	}
	return buffer[:size]
}

func shuffleRecords(target, source []byte, size int) {
	count := len(source) / size
	for index := range count {
		record := source[index*size : (index+1)*size]
		for offset, value := range record {
			target[offset*count+index] = value
		}
	}
}

func unshuffleRecords(target, source []byte, size int) {
	count := len(source) / size
	for index := range count {
		record := target[index*size : (index+1)*size]
		for offset := range record {
			record[offset] = source[offset*count+index]
		}
	}
}

func (self *database) compressing() bool {
	return self.config.Compression == CompressionZstd
}

func (self *database) evictFile(file *dataFile) error {
	if err := self.storeFile(file, self.dataPath(file.name)); err != nil {
		return fmt.Errorf("failed to store data file: %w", err)
	}
	self.releaseFile(file)
	return nil
}

func (self *database) flushFiles() error {
	var result error
	for index := range self.files {
		if file := &self.files[index]; file.packed && file.dirty && file.data != nil {
			result = errors.Join(result, self.storeFile(file, self.dataPath(file.name)))
		}
	}
	return result
}

func (self *database) getBuffer() []byte {
	packer := self.getPacker()
	packer.loaded++
	if length := len(packer.buffers); length != 0 {
		result := packer.buffers[length-1]
		packer.buffers = packer.buffers[:length-1]
		clear(result)
		return result
	}
	return make([]byte, HeaderSize+self.config.FileSize)
}

func (self *database) getPacker() *packer {
	if self.packer == nil {
		level, _ := encoderLevel(self.config.CompressionLevel)
		encoder, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(level),
			zstd.WithEncoderConcurrency(1), zstd.WithZeroFrames(true))
		decoder, _ := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
		self.packer = &packer{encoder: encoder, decoder: decoder}
	}
	return self.packer
}

func (self *database) loadFile(file *dataFile) error {
	if !file.packed {
		return nil
	}
	packer := self.getPacker()
	packer.clock++
	file.used = packer.clock
	if file.data != nil {
		return nil
	}
	path := self.dataPath(file.name)
	handle, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open packed data file '%v': %w", path, err)
	}
	defer handle.Close()
	info, err := handle.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat packed data file '%v': %w", path, err)
	}
	packer.packed = resizeBuffer(packer.packed, int(info.Size()))
	recordSize := self.config.RecordSize
	if _, err = io.ReadFull(handle, packer.packed); err != nil {
		return fmt.Errorf("failed to read packed data file '%v': %w", path, err)
	} else if count, start, err := self.readPackedHeader(packer.packed); err != nil {
		return fmt.Errorf("failed to read header of packed data file '%v': %w", path, err)
	} else if count != file.count || start != file.start {
		return fmt.Errorf("packed data file '%v' has changed (%v records)", path, count)
	} else if packer.plain, err = packer.decoder.DecodeAll(packer.packed[PackedHeaderSize:],
		packer.plain[:0]); err != nil {
		return fmt.Errorf("failed to decompress data file '%v': %w", path, err)
	} else if len(packer.plain) != count*recordSize {
		return fmt.Errorf("unexpected decompressed size (%v) of data file '%v'",
			len(packer.plain), path)
	}
	// NOTE: The offset is kept because readers use it under RLock without the cache lock.
	file.data = self.getBuffer()
	unshuffleRecords(file.data[file.offset:], packer.plain, recordSize)
	binary.NativeEndian.PutUint64(file.data, HeaderMagic)
	binary.NativeEndian.PutUint64(file.data[KeySize:], uint64((file.offset-HeaderSize)/recordSize))
	return nil
}

func (self *database) openPacked(file *dataFile, handle *os.File) error {
	header := make([]byte, PackedHeaderSize)
	if _, err := io.ReadFull(handle, header); err != nil {
		return fmt.Errorf("failed to read packed header: %w", err)
	} else if file.count, file.start, err = self.readPackedHeader(header); err != nil {
		return fmt.Errorf("failed to parse packed header: %w", err)
	}
	file.last = binary.NativeEndian.Uint64(header[3*KeySize:])
	file.packed, file.offset, file.data = true, HeaderSize, nil
	return nil
}

func (self *database) readPackedHeader(header []byte) (int, uint64, error) {
	if len(header) < PackedHeaderSize {
		return 0, 0, fmt.Errorf("packed header is too short (%v)", len(header))
	} else if magic := binary.NativeEndian.Uint64(header); magic != PackedMagic {
		return 0, 0, fmt.Errorf("invalid packed header magic (%#x)", magic)
	} else if count := int(binary.NativeEndian.Uint64(header[KeySize:])); count <= 0 ||
		count > self.capacity() {
		return 0, 0, fmt.Errorf("invalid packed record count (%v)", count)
	} else {
		return count, binary.NativeEndian.Uint64(header[2*KeySize:]), nil
	}
}

func (self *database) releaseFile(file *dataFile) {
	if !file.packed {
		file.freeFunc()
		file.freeFunc = NilFreeFunc
	} else if file.data != nil {
		packer := self.getPacker()
		packer.buffers = append(packer.buffers, file.data)
		packer.loaded--
		file.data = nil
	}
}

func (self *database) storeFile(file *dataFile, path string) error {
	if !file.packed || !file.dirty || file.data == nil {
		return nil
	}
	packer, recordSize := self.getPacker(), self.config.RecordSize
	records := self.records(file)
	packer.plain = resizeBuffer(packer.plain, len(records))
	shuffleRecords(packer.plain, records, recordSize)
	header := packer.packed[:0]
	header = binary.NativeEndian.AppendUint64(header, PackedMagic)
	header = binary.NativeEndian.AppendUint64(header, uint64(file.count))
	header = binary.NativeEndian.AppendUint64(header, file.start)
	header = binary.NativeEndian.AppendUint64(header, file.last)
	header = binary.NativeEndian.AppendUint64(header, uint64(len(records)))
	packer.packed = packer.encoder.EncodeAll(packer.plain, header)
	if err := writeFile(path, packer.packed); err != nil {
		return fmt.Errorf("failed to write packed data file '%v': %w", path, err)
	}
	file.dirty = false
	return nil
}

func (self *database) trimCache() error {
	if self.packer == nil {
		return nil
	}
	var result error
	for self.packer.loaded > max(self.config.CacheFiles, 1) {
		victim := -1
		for index := range self.files {
			if file := &self.files[index]; file.packed && file.data != nil &&
				(victim < 0 || file.used < self.files[victim].used) {
				victim = index
			}
		}
		if victim < 0 {
			break
		} else if err := self.evictFile(&self.files[victim]); err != nil {
			result = errors.Join(result, err)
			break
		}
	}
	return result
}
