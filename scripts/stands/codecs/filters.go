package main

import (
	"math"
	"unsafe"
)

type filter struct {
	name       string
	encodeFunc func(fields int, source, target []byte) int
	decodeFunc func(fields int, source, target []byte, scratch []uint64)
}

const (
	FieldSize   = 8
	MaxDecimals = 9
	RawScale    = 0xff
	SafeInteger = 1 << 53
)

var Pow10 = [MaxDecimals + 1]float64{1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9}

// NOTE: none, f1 and f2 are the filters 0, 1 and 2 of go-series (copies of latest/filter.go);
// s1, d1 and d2 are hypotheses: s1 is f1 with zigzag deltas split into byte planes, d1 is s1 over
// prices turned into whole numbers of the smallest decimal step that gives them back exactly,
// d2 is d1 without the byte planes.
func filters() []filter {
	return []filter{
		{name: "none", encodeFunc: encodeCopy, decodeFunc: decodeCopy},
		{name: "f1", encodeFunc: encodeColumns, decodeFunc: decodeColumns},
		{name: "f2", encodeFunc: encodeKeyColumn, decodeFunc: decodeKeyColumn},
		{name: "s1", encodeFunc: encodeShuffle, decodeFunc: decodeShuffle},
		{name: "d1", encodeFunc: encodeDecimal, decodeFunc: decodeDecimal},
		{name: "d2", encodeFunc: encodeDecimalWords, decodeFunc: decodeDecimalWords},
	}
}

func filterNames() []string {
	result := []string{}
	for _, item := range filters() {
		result = append(result, item.name)
	}
	return result
}

func findFilter(name string) (filter, bool) {
	for _, item := range filters() {
		if item.name == name {
			return item, true
		}
	}
	return filter{}, false
}

func alignSize(size int) int {
	return (size + FieldSize - 1) &^ (FieldSize - 1)
}

// NOTE: Both slices hold whole records and start at an 8-byte boundary.
func makeFields(data []byte) []uint64 {
	return unsafe.Slice((*uint64)(unsafe.Pointer(unsafe.SliceData(data))), len(data)/FieldSize)
}

func zigzag(delta uint64) uint64 {
	return delta<<1 ^ uint64(int64(delta)>>63)
}

func unzigzag(value uint64) uint64 {
	return value>>1 ^ -(value & 1)
}

func encodeCopy(fields int, source, target []byte) int {
	return copy(target, source)
}

func decodeCopy(fields int, source, target []byte, scratch []uint64) {
	copy(target, source)
}

func encodeColumns(fields int, source, target []byte) int {
	values, result := makeFields(source), makeFields(target)
	count := len(values) / fields
	for field := range fields {
		column, previous := result[field*count:(field+1)*count], uint64(0)
		for index := range column {
			value := values[index*fields+field]
			column[index], previous = value-previous, value
		}
	}
	return len(source)
}

func decodeColumns(fields int, source, target []byte, scratch []uint64) {
	values, result := makeFields(source), makeFields(target)
	count := len(result) / fields
	for field := range fields {
		column, sum := values[field*count:(field+1)*count], uint64(0)
		for index, value := range column {
			sum += value
			result[index*fields+field] = sum
		}
	}
}

func encodeKeyColumn(fields int, source, target []byte) int {
	values, result := makeFields(source), makeFields(target)
	count := len(values) / fields
	keys, rest, previous := result[:count], result[count:], uint64(0)
	for index := range keys {
		value := values[index*fields]
		keys[index], previous = value-previous, value
	}
	if width := fields - 1; width != 0 && count != 0 {
		copy(rest[:width], values[1:fields])
		for index := 1; index < count; index++ {
			record, prior := values[index*fields+1:(index+1)*fields],
				values[(index-1)*fields+1:index*fields]
			row := rest[index*width : (index+1)*width]
			for field := range row {
				row[field] = record[field] - prior[field]
			}
		}
	}
	return len(source)
}

func decodeKeyColumn(fields int, source, target []byte, scratch []uint64) {
	values, result := makeFields(source), makeFields(target)
	count := len(result) / fields
	keys, rest, sum := values[:count], values[count:], uint64(0)
	for index, value := range keys {
		sum += value
		result[index*fields] = sum
	}
	if width := fields - 1; width != 0 && count != 0 {
		copy(result[1:fields], rest[:width])
		for index := 1; index < count; index++ {
			record, prior := result[index*fields+1:(index+1)*fields],
				result[(index-1)*fields+1:index*fields]
			row := rest[index*width : (index+1)*width]
			for field := range row {
				record[field] = prior[field] + row[field]
			}
		}
	}
}

func encodeShuffle(fields int, source, target []byte) int {
	values := makeFields(source)
	count := len(values) / fields
	column := make([]uint64, count)
	for field := range fields {
		previous := uint64(0)
		for index := range column {
			value := values[index*fields+field]
			column[index], previous = zigzag(value-previous), value
		}
		shuffleColumn(column, target[field*count*FieldSize:(field+1)*count*FieldSize])
	}
	return len(source)
}

func decodeShuffle(fields int, source, target []byte, scratch []uint64) {
	values := makeFields(target)
	count := len(values) / fields
	for field := range fields {
		planes, sum := source[field*count*FieldSize:(field+1)*count*FieldSize], uint64(0)
		for index := range count {
			sum += unzigzag(gather(planes, count, index))
			values[index*fields+field] = sum
		}
	}
}

// NOTE: The page starts with one scale per field (RawScale: the bits of the field), then the
// fields go as in s1 (d1) or as zigzag deltas of 8 bytes (d2); a price p of scale s goes as the
// whole number round(p * 10^s).
func encodeDecimal(fields int, source, target []byte) int {
	return encodeScaled(fields, source, target, true)
}

func encodeDecimalWords(fields int, source, target []byte) int {
	return encodeScaled(fields, source, target, false)
}

func encodeScaled(fields int, source, target []byte, shuffle bool) int {
	values := makeFields(source)
	count, header := len(values)/fields, alignSize(fields)
	column := make([]uint64, count)
	clear(target[:header])
	for field := range fields {
		scale := findScale(values, fields, field)
		target[field] = scale
		previous := uint64(0)
		for index := range column {
			value := values[index*fields+field]
			if scale != RawScale {
				value = uint64(int64(math.Round(math.Float64frombits(value) * Pow10[scale])))
			}
			column[index], previous = zigzag(value-previous), value
		}
		offset := header + field*count*FieldSize
		if shuffle {
			shuffleColumn(column, target[offset:offset+count*FieldSize])
		} else {
			copy(makeFields(target[offset:offset+count*FieldSize]), column)
		}
	}
	return header + len(source)
}

func decodeDecimal(fields int, source, target []byte, scratch []uint64) {
	values := makeFields(target)
	count, header := len(values)/fields, alignSize(fields)
	for field := range fields {
		offset := header + field*count*FieldSize
		planes, sum := source[offset:offset+count*FieldSize], uint64(0)
		if scale := source[field]; scale == RawScale {
			for index := range count {
				sum += unzigzag(gather(planes, count, index))
				values[index*fields+field] = sum
			}
		} else {
			power := Pow10[scale]
			for index := range count {
				sum += unzigzag(gather(planes, count, index))
				values[index*fields+field] = math.Float64bits(float64(int64(sum)) / power)
			}
		}
	}
}

func decodeDecimalWords(fields int, source, target []byte, scratch []uint64) {
	values := makeFields(target)
	count, header := len(values)/fields, alignSize(fields)
	words := makeFields(source[header:])
	for field := range fields {
		column, sum := words[field*count:(field+1)*count], uint64(0)
		if scale := source[field]; scale == RawScale {
			for index, value := range column {
				sum += unzigzag(value)
				values[index*fields+field] = sum
			}
		} else {
			power := Pow10[scale]
			for index, value := range column {
				sum += unzigzag(value)
				values[index*fields+field] = math.Float64bits(float64(int64(sum)) / power)
			}
		}
	}
}

func findScale(values []uint64, fields, field int) byte {
	for scale := range MaxDecimals + 1 {
		if decimalColumn(values, fields, field, Pow10[scale]) {
			return byte(scale)
		}
	}
	return RawScale
}

func decimalColumn(values []uint64, fields, field int, power float64) bool {
	for index := field; index < len(values); index += fields {
		if scaled := math.Float64frombits(values[index]) * power; !(math.Abs(scaled) <
			SafeInteger) {
			return false
		} else if number := math.Round(scaled); math.Float64bits(number/power) != values[index] {
			return false
		}
	}
	return true
}

func shuffleColumn(column []uint64, target []byte) {
	count := len(column)
	for plane := range FieldSize {
		shift, bytes := plane*8, target[plane*count:(plane+1)*count]
		for index, value := range column {
			bytes[index] = byte(value >> shift)
		}
	}
}

func gather(planes []byte, count, index int) uint64 {
	return uint64(planes[index]) | uint64(planes[count+index])<<8 |
		uint64(planes[2*count+index])<<16 | uint64(planes[3*count+index])<<24 |
		uint64(planes[4*count+index])<<32 | uint64(planes[5*count+index])<<40 |
		uint64(planes[6*count+index])<<48 | uint64(planes[7*count+index])<<56
}
