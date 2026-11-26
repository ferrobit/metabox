//go:build !windows

package walker

/*
#cgo pkg-config: libarchive
#include "libarchive.h"
*/
import "C"

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"runtime/cgo"
	"strings"
	"unsafe"
)

type archiveInput struct {
	reader io.Reader
	buffer []byte
	err    error
}

type archiveEntry struct {
	name    string
	size    int64
	regular bool
}

type archiveReader struct {
	archive *C.struct_archive
	source  *C.walker_source
	handle  cgo.Handle
	input   *archiveInput
	entry   *C.struct_archive_entry
}

const ArchiveBlock = 1 << 16

func openArchive(file *os.File, reader io.Reader) (*archiveReader, FreeFunc, error) {
	archive := C.archive_read_new()
	if archive == nil {
		return nil, NilFreeFunc, errors.New("failed to allocate archive reader")
	}
	result := &archiveReader{archive: archive}
	dispose := true
	defer func() {
		if dispose {
			result.free()
		}
	}()
	C.archive_read_support_filter_all(archive)
	// NOTE: Mtree is left out on purpose: it takes plain text lines for file names.
	C.archive_read_support_format_7zip(archive)
	C.archive_read_support_format_ar(archive)
	C.archive_read_support_format_cab(archive)
	C.archive_read_support_format_cpio(archive)
	C.archive_read_support_format_empty(archive)
	C.archive_read_support_format_iso9660(archive)
	C.archive_read_support_format_lha(archive)
	C.archive_read_support_format_rar(archive)
	C.archive_read_support_format_rar5(archive)
	C.archive_read_support_format_tar(archive)
	C.archive_read_support_format_warc(archive)
	C.archive_read_support_format_xar(archive)
	C.archive_read_support_format_zip(archive)
	C.archive_read_support_format_raw(archive)
	if file != nil {
		name := C.CString(file.Name())
		defer C.free(unsafe.Pointer(name))
		if C.archive_read_open_filename(archive, name, ArchiveBlock) != C.ARCHIVE_OK {
			return nil, NilFreeFunc, result.failure()
		}
	} else if err := result.attach(reader); err != nil {
		return nil, NilFreeFunc, err
	} else if C.walker_open(archive, result.source) != C.ARCHIVE_OK {
		return nil, NilFreeFunc, result.failure()
	}
	dispose = false
	return result, result.free, nil
}

//export walkerRead
func walkerRead(archive *C.struct_archive, source *C.walker_source,
	block *unsafe.Pointer) C.la_ssize_t {
	input := cgo.Handle(source.handle).Value().(*archiveInput)
	*block = source.buffer
	for {
		if count, err := input.reader.Read(input.buffer); count > 0 {
			return C.la_ssize_t(count)
		} else if errors.Is(err, io.EOF) {
			return 0
		} else if err != nil {
			input.err = err
			message := C.CString(err.Error())
			defer C.free(unsafe.Pointer(message))
			C.walker_set_error(archive, message)
			return C.ARCHIVE_FATAL
		}
	}
}

func (self *walker) walkArchive(name string, kind Kind, size int64, reader *bufio.Reader,
	file *os.File, depth int) error {
	if file == nil && (kind == KindZip || kind == KindSevenZip) {
		return self.spool(name, kind, reader, depth)
	}
	archive, freeFunc, err := openArchive(file, reader)
	defer freeFunc()
	if err != nil {
		return fmt.Errorf("failed to open archive '%v': %w", name, err)
	}
	base := name
	for index := 0; ; index++ {
		entry, err := archive.next()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to read archive '%v': %w", name, err)
		} else if raw := archive.raw(); raw && !archive.compressed() {
			return fmt.Errorf("unrecognized archive format of '%v'", name)
		} else if raw {
			return self.walkStream(innerName(name), -1, archive, nil, depth+1)
		} else if index == 0 && archive.compressed() {
			base = innerName(name)
		}
		if !entry.regular || hidden(entry.name) {
			continue
		} else if err = self.walkStream(path.Join(base, entry.name), entry.size, archive, nil,
			depth+1); err != nil {
			return err
		}
	}
}

func (self *archiveReader) attach(reader io.Reader) error {
	if self.source = (*C.walker_source)(C.calloc(1, C.sizeof_walker_source)); self.source == nil {
		return errors.New("failed to allocate archive source")
	} else if self.source.buffer = C.malloc(ArchiveBlock); self.source.buffer == nil {
		return errors.New("failed to allocate archive buffer")
	}
	self.source.size = ArchiveBlock
	self.input = &archiveInput{reader: reader,
		buffer: unsafe.Slice((*byte)(self.source.buffer), ArchiveBlock)}
	self.handle = cgo.NewHandle(self.input)
	self.source.handle = C.uintptr_t(self.handle)
	return nil
}

func (self *archiveReader) free() {
	C.archive_read_free(self.archive)
	if self.handle != 0 {
		self.handle.Delete()
	}
	if self.source != nil {
		C.free(self.source.buffer)
		C.free(unsafe.Pointer(self.source))
	}
}

func (self *archiveReader) failure() error {
	if self.input != nil && self.input.err != nil {
		return self.input.err
	} else if message := C.archive_error_string(self.archive); message != nil {
		return errors.New(C.GoString(message))
	}
	return errors.New("unknown archive error")
}

func (self *archiveReader) next() (archiveEntry, error) {
	if code := C.archive_read_next_header(self.archive, &self.entry); code == C.ARCHIVE_EOF {
		return archiveEntry{}, io.EOF
	} else if code != C.ARCHIVE_OK && code != C.ARCHIVE_WARN {
		return archiveEntry{}, self.failure()
	}
	result := archiveEntry{size: -1, regular: C.walker_entry_regular(self.entry) != 0}
	if name := C.archive_entry_pathname_utf8(self.entry); name != nil {
		result.name = C.GoString(name)
	} else if name = C.archive_entry_pathname(self.entry); name != nil {
		result.name = C.GoString(name)
	}
	if result.name = strings.ReplaceAll(result.name, `\`, "/"); result.name == "" {
		result.name = "unnamed"
	}
	if C.archive_entry_size_is_set(self.entry) != 0 {
		result.size = int64(C.archive_entry_size(self.entry))
	}
	return result, nil
}

func (self *archiveReader) raw() bool {
	return C.archive_format(self.archive)&C.ARCHIVE_FORMAT_BASE_MASK == C.ARCHIVE_FORMAT_RAW
}

func (self *archiveReader) compressed() bool {
	return C.archive_filter_count(self.archive) > 1
}

func (self *archiveReader) Read(target []byte) (int, error) {
	if len(target) == 0 {
		return 0, nil
	} else if count := C.archive_read_data(self.archive, unsafe.Pointer(unsafe.SliceData(target)),
		C.size_t(len(target))); count > 0 {
		return int(count), nil
	} else if count == 0 {
		return 0, io.EOF
	} else {
		return 0, self.failure()
	}
}
