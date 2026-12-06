package metatrader5

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf16"
)

type fileBlock struct {
	date   uint16
	count  int
	size   int
	offset int
}

const (
	titleOffset  = 0x84
	symbolOffset = 0xA4
	indexOffset  = 0xE4
	symbolSize   = 64
	titleSize    = 32
	dateOffset   = 1970
	maxFileSize  = 1 << 30
)

// NOTE: Days of a file are read in the order of their dates, whatever order the blocks have.
func sortBlocks(blocks []fileBlock, length int) error {
	slices.SortFunc(blocks, func(first, second fileBlock) int {
		return cmp.Compare(first.date, second.date)
	})
	for index, block := range blocks {
		if block.offset < 0 || block.size < 0 || block.offset+block.size > length {
			return fmt.Errorf("day %v is out of the file (offset %v, size %v)",
				packedDate(block.date), block.offset, block.size)
		} else if index > 0 && blocks[index-1].date == block.date {
			return fmt.Errorf("day %v is listed twice", packedDate(block.date))
		}
	}
	return nil
}

// NOTE: A file is read whole at open: the days of a tick file go from the newest one.
func readFile(reader io.Reader, header int) ([]byte, error) {
	result, err := io.ReadAll(io.LimitReader(reader, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	} else if len(result) > maxFileSize {
		return nil, fmt.Errorf("file is larger than %v bytes", maxFileSize)
	} else if len(result) < header {
		return nil, fmt.Errorf("file header is shorter than %v bytes (%v)", header, len(result))
	}
	return result, nil
}

func probeHeader(head []byte, version uint32, title string) bool {
	return len(head) >= indexOffset && binary.LittleEndian.Uint32(head) == version &&
		readString(head[titleOffset:titleOffset+titleSize]) == title
}

func readString(data []byte) string {
	units := make([]uint16, 0, len(data)/2)
	for offset := 0; offset+1 < len(data); offset += 2 {
		if unit := binary.LittleEndian.Uint16(data[offset:]); unit == 0 {
			break
		} else {
			units = append(units, unit)
		}
	}
	return string(utf16.Decode(units))
}

func headerSymbol(head []byte) string {
	if len(head) < symbolOffset+symbolSize {
		return ""
	}
	return strings.TrimSpace(readString(head[symbolOffset : symbolOffset+symbolSize]))
}

// NOTE: The header of a file names its symbol. A file without one takes the name of its folder:
// the terminal keeps the files as Bases/<server>/<history or ticks>/<symbol>/<file>.
func fileSymbol(name, header string) string {
	parts := strings.FieldsFunc(strings.ReplaceAll(name, "\\", "/"), func(char rune) bool {
		return char == '/'
	})
	if count := len(parts); header != "" || count < 2 {
		return header
	} else {
		return parts[count-2]
	}
}

func packedDate(value uint16) string {
	return fmt.Sprintf("%04d.%02d.%02d", int(value>>9)+dateOffset, value>>5&0x0F, value&0x1F)
}
