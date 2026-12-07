package main

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

type result struct {
	impl        string
	codec       string
	filter      string
	original    int64
	packed      int64
	compress    float64
	decompress  float64
	filterSpeed float64
	failed      string
}

type filtered struct {
	fields   int
	pages    [][]byte
	sizes    []int
	original int64
}

const PageSlack = 64 << 10

func makeAligned(size int) []byte {
	words := make([]uint64, (size+FieldSize-1)/FieldSize)
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(words))), size)
}

func (self *stand) filterPages(filter filter, item sample, pages [][]byte) (filtered, float64,
	error) {
	result := filtered{fields: item.recordSize / FieldSize}
	scratch, buffer := make([]uint64, self.options.pageSize/FieldSize),
		makeAligned(self.options.pageSize)
	for _, page := range pages {
		target := makeAligned(self.options.pageSize)
		count := filter.encodeFunc(result.fields, page, target)
		result.pages, result.sizes = append(result.pages, target[:count]),
			append(result.sizes, len(page))
		result.original += int64(len(page))
	}
	for index, page := range result.pages {
		target := buffer[:result.sizes[index]]
		if filter.decodeFunc(result.fields, page, target, scratch); !bytes.Equal(target,
			pages[index]) {
			return filtered{}, 0, fmt.Errorf("page %v differs after decoding", index)
		}
	}
	best := 0.0
	for range self.options.passes {
		start := time.Now()
		for index, page := range result.pages {
			filter.decodeFunc(result.fields, page, buffer[:result.sizes[index]], scratch)
		}
		best = max(best, float64(result.original)/time.Since(start).Seconds()/Megabyte)
	}
	return result, best, nil
}

func (self *stand) measureGo(spec goCodecSpec, filterName string, data filtered) result {
	result := result{impl: "Go", codec: spec.name, filter: filterName, original: data.original}
	codec, err := spec.makeFunc(self.options)
	if err != nil {
		result.failed = err.Error()
		return result
	}
	buffers, packed := make([][]byte, len(data.pages)), make([][]byte, len(data.pages))
	for index, page := range data.pages {
		buffers[index] = make([]byte, 0, len(page)+len(page)/2+PageSlack)
	}
	start := time.Now()
	for index, page := range data.pages {
		if packed[index], err = codec.encodeFunc(buffers[index], page); err != nil {
			result.failed = fmt.Sprintf("page %v: %v", index, err)
			return result
		}
		result.packed += int64(len(packed[index]))
	}
	result.compress = float64(data.original) / time.Since(start).Seconds() / Megabyte
	target := makeAligned(self.options.pageSize)
	for index, page := range data.pages {
		if output, err := codec.decodeFunc(target[:len(page)], packed[index]); err != nil {
			result.failed = fmt.Sprintf("page %v: %v", index, err)
			return result
		} else if !bytes.Equal(output, page) {
			result.failed = fmt.Sprintf("page %v differs after decompression", index)
			return result
		}
	}
	for range self.options.passes {
		start := time.Now()
		for index, page := range data.pages {
			if _, err = codec.decodeFunc(target[:len(page)], packed[index]); err != nil {
				result.failed = fmt.Sprintf("page %v: %v", index, err)
				return result
			}
		}
		result.decompress = max(result.decompress, float64(data.original)/
			time.Since(start).Seconds()/Megabyte)
	}
	return result
}

// NOTE: lzbench cuts the file into blocks of the page size, so every page but the last one is
// padded with zeros to the page size; speeds and ratio are counted on the original records.
func (self *stand) measureC(path, filterName string, data filtered) ([]result, error) {
	var content bytes.Buffer
	for index, page := range data.pages {
		content.Write(page)
		if index != len(data.pages)-1 {
			content.Write(make([]byte, self.options.pageSize-len(page)))
		}
	}
	if err := os.WriteFile(path, content.Bytes(), 0o644); err != nil {
		return nil, fmt.Errorf("failed to write pages '%v': %w", path, err)
	}
	defer func() { _ = os.Remove(path) }()
	arguments := append([]string{"-x", "-o4", fmt.Sprintf("-b%v", self.options.pageSize>>10)},
		strings.Fields(self.options.cTimes)...)
	arguments = append(arguments, "-e"+self.options.cCodecs, path)
	command := exec.Command(self.options.lzbench, arguments...)
	var output, remarks bytes.Buffer
	command.Stdout, command.Stderr = &output, &remarks
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("failed to run '%v': %w %v", self.options.lzbench, err,
			strings.TrimSpace(remarks.String()))
	}
	result := []result{}
	scanner := bufio.NewScanner(&output)
	for scanner.Scan() {
		if row, ok := parseLzbench(scanner.Text(), filterName, data.original); ok {
			result = append(result, row)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("no results of lzbench: %v %v", strings.TrimSpace(output.String()),
			strings.TrimSpace(remarks.String()))
	}
	return result, nil
}

func parseLzbench(line, filterName string, original int64) (result, bool) {
	fields := strings.Split(line, ",")
	if len(fields) < 7 {
		return result{}, false
	}
	compress, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return result{}, false
	}
	decompress, _ := strconv.ParseFloat(fields[2], 64)
	size, _ := strconv.ParseInt(fields[3], 10, 64)
	packed, _ := strconv.ParseInt(fields[4], 10, 64)
	row := result{impl: "C", codec: fields[0], filter: filterName, original: original,
		packed: packed}
	if size == 0 || packed == 0 || decompress == 0 {
		row.failed = "no compressed size or speed"
		return row, true
	}
	if strings.HasPrefix(row.codec, "go-brrr") {
		row.impl = "Go/C"
	}
	scale := float64(original) / float64(size)
	row.compress, row.decompress = compress*scale, decompress*scale
	return row, true
}

func (self result) ratio() float64 {
	if self.packed == 0 {
		return 0
	}
	return float64(self.original) / float64(self.packed)
}

func (self result) read() float64 {
	if self.decompress == 0 || self.filterSpeed == 0 {
		return 0
	}
	return 1 / (1/self.decompress + 1/self.filterSpeed)
}

func (self result) check() string {
	if self.failed != "" {
		return "FAIL: " + self.failed
	}
	return "ok"
}

func (self result) reference() bool {
	return self.failed != "" || strings.HasPrefix(self.codec, "memcpy")
}

// NOTE: A row is on the front when no other row has both a higher ratio and a faster
// decompression: the best ratio for its speed.
func frontMarks(results []result) []bool {
	marks := make([]bool, len(results))
	for index, current := range results {
		if current.reference() {
			continue
		}
		marks[index] = !slices.ContainsFunc(results, func(other result) bool {
			return !other.reference() && other.ratio() >= current.ratio() &&
				other.decompress >= current.decompress && (other.ratio() > current.ratio() ||
				other.decompress > current.decompress)
		})
	}
	return marks
}

func (self *stand) printTable(title string, notes []string, results []result) {
	results = slices.Clone(results)
	slices.SortStableFunc(results, func(left, right result) int {
		return cmp.Compare(right.decompress, left.decompress)
	})
	marks := frontMarks(results)
	fmt.Printf("\n%v\n%v\n", title, strings.Join(notes, ", "))
	fmt.Printf("%4v  %-4v %-30v %-6v %7v %10v %10v %10v %-5v %v\n", "#", "impl", "codec",
		"filter", "ratio", "compress", "decompress", "read", "front", "check")
	fmt.Fprintf(&self.report, "\n## %v\n\n%v.\n\n", title, strings.Join(notes, ", "))
	fmt.Fprintf(&self.report, "| # | impl | codec | filter | ratio | compress MB/s | "+
		"decompress MB/s | read MB/s | front |\n|--:|---|---|---|--:|--:|--:|--:|:-:|\n")
	for index, row := range results {
		mark := ""
		if marks[index] {
			mark = "*"
		}
		if row.failed != "" {
			fmt.Printf("%4v  %-4v %-30v %-6v %v\n", index+1, row.impl, row.codec, row.filter,
				row.check())
			fmt.Fprintf(&self.report, "| %v | %v | %v | %v | FAIL | | | | |\n", index+1,
				row.impl, row.codec, row.filter)
			continue
		}
		fmt.Printf("%4v  %-4v %-30v %-6v %6.2fx %10.1f %10.0f %10.0f %-5v %v\n", index+1,
			row.impl, row.codec, row.filter, row.ratio(), row.compress, row.decompress,
			row.read(), mark, row.check())
		fmt.Fprintf(&self.report, "| %v | %v | %v | %v | %.2f | %.1f | %.0f | %.0f | %v |\n",
			index+1, row.impl, row.codec, row.filter, row.ratio(), row.compress, row.decompress,
			row.read(), mark)
	}
}

func (self *stand) reportHeader() {
	fmt.Fprintf(&self.report, "# Codecs on market data\n\n%v, %v, %v, %v.\n\n",
		time.Now().Format("2006-01-02 15:04"), cpuName(), runtime.Version(), lzbenchVersion(
			self.options.lzbench))
	fmt.Fprintf(&self.report, "Speeds in MB/s (10^6 bytes) of the original records, one "+
		"thread; decompress: the codec, read: the codec and the filter; front: no row has a "+
		"higher ratio and a faster decompression. Filters: none (format 5), f1, f2 (go-series), "+
		"s1 (f1, zigzag, byte planes), d1 (s1 of decimal prices), d2 (decimal prices, zigzag, "+
		"without byte planes).\n")
}

func cpuName() string {
	if data, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if name, value, ok := strings.Cut(line, ":"); ok &&
				strings.TrimSpace(name) == "model name" {
				return strings.TrimSpace(value)
			}
		}
	}
	return runtime.GOARCH
}

func lzbenchVersion(path string) string {
	if path == "" || path == "none" {
		return "no lzbench"
	} else if output, err := exec.Command(path, "-V").CombinedOutput(); err == nil {
		if line, _, _ := strings.Cut(strings.TrimSpace(string(output)), "\n"); line != "" {
			return line
		}
	}
	return "lzbench"
}
