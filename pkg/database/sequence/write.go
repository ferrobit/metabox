package sequence

import (
	"fmt"
	"os"

	"orion.io/tools/metabox/pkg/market/base/quote"
)

func (database *fileDatabase) Write(data []byte) error {
	database.locker.Lock()
	defer database.locker.Unlock()
	if err := database.write(data); err != nil {
		return fmt.Errorf("sequence.Write failed: %w", err)
	}
	return nil
}

func (database *fileDatabase) WriteQuotes(quotes []quote.Quote) error {
	if database.config.RecordSize != QuoteSize {
		return fmt.Errorf("sequence.WriteQuotes failed: record size is not quote size (%v)",
			database.config.RecordSize)
	}
	return database.Write(quoteBytes(quotes))
}

func (database *fileDatabase) write(data []byte) error {
	recordSize := database.config.RecordSize
	if len(data)%recordSize != 0 {
		return fmt.Errorf("data size is not a multiple of record size (%v)", len(data))
	} else if err := database.checkOrder(data); err != nil {
		return fmt.Errorf("failed to check record order: %w", err)
	}
	capacity := database.config.FileSize / recordSize
	for offset := 0; offset < len(data); {
		length := len(database.files)
		if length == 0 || database.files[length-1].count == capacity {
			if err := database.addFile(database.recordKey(data[offset:], 0)); err != nil {
				return fmt.Errorf("failed to add data file: %w", err)
			}
			length++
		}
		file := &database.files[length-1]
		count := min(capacity-file.count, (len(data)-offset)/recordSize)
		position, size := file.count*recordSize, (file.count+count)*recordSize
		if err := database.writer.Truncate(int64(size)); err != nil {
			return fmt.Errorf("failed to resize data file '%v': %w", database.writer.Name(), err)
		}
		copy(file.data[position:size], data[offset:offset+count*recordSize])
		file.count += count
		offset += count * recordSize
		database.last = database.recordKey(data[offset-recordSize:], 0)
	}
	return nil
}

func (database *fileDatabase) addFile(start uint64) error {
	file := dataFile{start: start, freeFunc: NilFreeFunc}
	if err := database.openFile(&file, os.O_RDWR|os.O_CREATE|os.O_EXCL); err != nil {
		return fmt.Errorf("failed to create data file %v: %w", start, err)
	}
	database.files = append(database.files, file)
	return nil
}

func (database *fileDatabase) checkOrder(data []byte) error {
	count := len(data) / database.config.RecordSize
	previous, hasPrevious := database.last, len(database.files) != 0
	for index := range count {
		key := database.recordKey(data, index)
		if hasPrevious && key <= previous {
			return fmt.Errorf("record %v key '%v' is not greater than '%v'", index, key, previous)
		}
		previous, hasPrevious = key, true
	}
	return nil
}
