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
	ShuffleBlock            = 8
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
	transposeRecords(target, source, size, count, false)
	transposeTail(target, source, size, count, false)
}

func transposeBlock(row0, row1, row2, row3, row4, row5, row6, row7 uint64) (uint64, uint64,
	uint64, uint64, uint64, uint64, uint64, uint64) {
	const mask8, mask16, mask32 = 0x00ff00ff00ff00ff, 0x0000ffff0000ffff, 0x00000000ffffffff
	row0, row1 = row0&mask8|(row1&mask8)<<8, (row0>>8)&mask8|row1&^mask8
	row2, row3 = row2&mask8|(row3&mask8)<<8, (row2>>8)&mask8|row3&^mask8
	row4, row5 = row4&mask8|(row5&mask8)<<8, (row4>>8)&mask8|row5&^mask8
	row6, row7 = row6&mask8|(row7&mask8)<<8, (row6>>8)&mask8|row7&^mask8
	row0, row2 = row0&mask16|(row2&mask16)<<16, (row0>>16)&mask16|row2&^mask16
	row1, row3 = row1&mask16|(row3&mask16)<<16, (row1>>16)&mask16|row3&^mask16
	row4, row6 = row4&mask16|(row6&mask16)<<16, (row4>>16)&mask16|row6&^mask16
	row5, row7 = row5&mask16|(row7&mask16)<<16, (row5>>16)&mask16|row7&^mask16
	row0, row4 = row0&mask32|(row4&mask32)<<32, (row0>>32)&mask32|row4&^mask32
	row1, row5 = row1&mask32|(row5&mask32)<<32, (row1>>32)&mask32|row5&^mask32
	row2, row6 = row2&mask32|(row6&mask32)<<32, (row2>>32)&mask32|row6&^mask32
	row3, row7 = row3&mask32|(row7&mask32)<<32, (row3>>32)&mask32|row7&^mask32
	return row0, row1, row2, row3, row4, row5, row6, row7
}

func transposeRecords(target, source []byte, size, count int, inverse bool) {
	if inverse {
		target, source = source, target
	}
	order := binary.LittleEndian
	// NOTE: Records are rows of the matrix, shuffled columns are its columns.
	for group := 0; group+ShuffleBlock <= size; group += ShuffleBlock {
		for base := 0; base+ShuffleBlock <= count; base += ShuffleBlock {
			rows, columns := source[base*size+group:], target[group*count+base:]
			var row0, row1, row2, row3, row4, row5, row6, row7 uint64
			if !inverse {
				row0, row1, row2, row3 = order.Uint64(rows), order.Uint64(rows[size:]),
					order.Uint64(rows[2*size:]), order.Uint64(rows[3*size:])
				row4, row5, row6, row7 = order.Uint64(rows[4*size:]), order.Uint64(rows[5*size:]),
					order.Uint64(rows[6*size:]), order.Uint64(rows[7*size:])
			} else {
				row0, row1, row2, row3 = order.Uint64(columns), order.Uint64(columns[count:]),
					order.Uint64(columns[2*count:]), order.Uint64(columns[3*count:])
				row4, row5, row6, row7 = order.Uint64(columns[4*count:]),
					order.Uint64(columns[5*count:]), order.Uint64(columns[6*count:]),
					order.Uint64(columns[7*count:])
			}
			row0, row1, row2, row3, row4, row5, row6, row7 = transposeBlock(row0, row1, row2, row3,
				row4, row5, row6, row7)
			if !inverse {
				order.PutUint64(columns, row0)
				order.PutUint64(columns[count:], row1)
				order.PutUint64(columns[2*count:], row2)
				order.PutUint64(columns[3*count:], row3)
				order.PutUint64(columns[4*count:], row4)
				order.PutUint64(columns[5*count:], row5)
				order.PutUint64(columns[6*count:], row6)
				order.PutUint64(columns[7*count:], row7)
			} else {
				order.PutUint64(rows, row0)
				order.PutUint64(rows[size:], row1)
				order.PutUint64(rows[2*size:], row2)
				order.PutUint64(rows[3*size:], row3)
				order.PutUint64(rows[4*size:], row4)
				order.PutUint64(rows[5*size:], row5)
				order.PutUint64(rows[6*size:], row6)
				order.PutUint64(rows[7*size:], row7)
			}
		}
	}
}

func transposeTail(target, source []byte, size, count int, inverse bool) {
	rows, columns := count/ShuffleBlock*ShuffleBlock, size/ShuffleBlock*ShuffleBlock
	for index := range count {
		first := columns
		if index >= rows {
			first = 0
		}
		for offset := first; offset < size; offset++ {
			if inverse {
				target[index*size+offset] = source[offset*count+index]
			} else {
				target[offset*count+index] = source[index*size+offset]
			}
		}
	}
}

func unshuffleRecords(target, source []byte, size int) {
	count := len(source) / size
	transposeRecords(target, source, size, count, true)
	transposeTail(target, source, size, count, true)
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
	result := self.takeBuffer()
	clear(result)
	return result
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
	file.data = self.takeBuffer()
	end := file.offset + len(packer.plain)
	clear(file.data[:file.offset])
	clear(file.data[end:])
	unshuffleRecords(file.data[file.offset:end], packer.plain, recordSize)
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

func (self *database) takeBuffer() []byte {
	packer := self.getPacker()
	packer.loaded++
	if length := len(packer.buffers); length != 0 {
		result := packer.buffers[length-1]
		packer.buffers = packer.buffers[:length-1]
		return result
	}
	return make([]byte, HeaderSize+self.config.FileSize)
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
