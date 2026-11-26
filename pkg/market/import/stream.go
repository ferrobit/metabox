package imports

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

type Stream struct {
	reader  *bufio.Reader
	decoder Decoder
	rates   RateDecoder
	data    quote.Data
	line    int
	last    uint64
	started bool
	done    bool
}

type utf16Reader struct {
	reader *bufio.Reader
}

func Open(importer Importer, source Source, reader io.Reader) (*Stream, error) {
	result := &Stream{}
	var err error
	switch importer := importer.(type) {
	case TickImporter:
		result.decoder, result.data = importer.NewDecoder(source), quote.DataTicks
		err = result.decoder.Validate()
	case RateImporter:
		result.rates, result.data = importer.NewRateDecoder(source), quote.DataCandles
		err = result.rates.Validate()
	default:
		err = errors.New("importer has no decoder")
	}
	if err != nil {
		return nil, fmt.Errorf("imports.Open failed to prepare '%v' decoder: %w",
			importer.Info().Format, err)
	}
	buffered := bufio.NewReaderSize(reader, LineSize)
	if prefix, err := buffered.Peek(3); err == nil && bytes.Equal(prefix,
		[]byte{0xEF, 0xBB, 0xBF}) {
		_, _ = buffered.Discard(3)
	} else if len(prefix) >= 2 && prefix[0] == 0xFF && prefix[1] == 0xFE {
		_, _ = buffered.Discard(2)
		buffered = bufio.NewReaderSize(&utf16Reader{reader: buffered}, LineSize)
	}
	result.reader = buffered
	return result, nil
}

func TickKey(tick *quote.Tick) uint64 {
	return binary.NativeEndian.Uint64(utils.MakeSlice(&tick.Time))
}

func RateKey(rate *quote.MqlRate) uint64 {
	return uint64(rate.Time)
}

func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}

func (self *Stream) Data() quote.Data {
	return self.data
}

func (self *Stream) Symbol() string {
	if self.rates != nil {
		return self.rates.Symbol()
	}
	return self.decoder.Symbol()
}

func (self *Stream) Read(target []quote.Tick) (int, error) {
	if self.decoder == nil {
		return 0, fmt.Errorf("stream has %v, not ticks", self.data)
	}
	result := 0
	for result < len(target) && !self.done {
		line, err := self.nextLine()
		if err != nil {
			return result, err
		} else if line == "" {
			continue
		}
		tick := &target[result]
		if ok, err := self.decoder.Decode(line, tick); err != nil {
			return result, fmt.Errorf("failed to decode line %v: %w", self.line, err)
		} else if !ok {
			continue
		}
		if key := TickKey(tick); self.started && key <= self.last {
			tick.Time = quote.NewTime(self.last+1, 0)
		}
		self.last, self.started = TickKey(tick), true
		result++
	}
	if result == 0 && self.done {
		return 0, io.EOF
	}
	return result, nil
}

func (self *Stream) ReadRates(target []quote.MqlRate) (int, error) {
	if self.rates == nil {
		return 0, fmt.Errorf("stream has %v, not candles", self.data)
	}
	result := 0
	for result < len(target) && !self.done {
		line, err := self.nextLine()
		if err != nil {
			return result, err
		} else if line == "" {
			continue
		}
		rate := &target[result]
		if ok, err := self.rates.Decode(line, rate); err != nil {
			return result, fmt.Errorf("failed to decode line %v: %w", self.line, err)
		} else if !ok {
			continue
		} else if rate.Time <= 0 {
			return result, fmt.Errorf("invalid bar time (%v) on line %v", rate.Time, self.line)
		}
		if key := RateKey(rate); self.started && key <= self.last {
			continue
		}
		self.last, self.started = RateKey(rate), true
		result++
	}
	if result == 0 && self.done {
		return 0, io.EOF
	}
	return result, nil
}

func (self *Stream) nextLine() (string, error) {
	data, err := self.reader.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return "", fmt.Errorf("line %v is longer than %v bytes", self.line+1, LineSize)
	} else if errors.Is(err, io.EOF) {
		self.done = true
	} else if err != nil {
		return "", fmt.Errorf("failed to read line %v: %w", self.line+1, err)
	}
	if self.line++; len(data) == 0 {
		return "", nil
	}
	line := unsafe.String(unsafe.SliceData(data), len(data))
	for len(line) != 0 && (line[len(line)-1] == '\n' || line[len(line)-1] == '\r') {
		line = line[:len(line)-1]
	}
	if isBlank(line) {
		return "", nil
	}
	return line, nil
}

func (self *utf16Reader) Read(target []byte) (int, error) {
	result := 0
	for result < len(target) {
		var pair [2]byte
		if _, err := io.ReadFull(self.reader, pair[:]); err != nil {
			if result != 0 && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
				return result, nil
			} else if errors.Is(err, io.ErrUnexpectedEOF) {
				return result, io.EOF
			}
			return result, err
		} else if pair[1] != 0 || pair[0] >= 0x80 {
			return result, fmt.Errorf("unsupported UTF-16 character 0x%02X%02X", pair[1], pair[0])
		}
		target[result] = pair[0]
		if result++; self.reader.Buffered() == 0 {
			break
		}
	}
	return result, nil
}
