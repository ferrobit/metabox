package walker

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type File struct {
	Path   string
	Size   int64
	Reader *bufio.Reader
}

type VisitFunc func(file *File) error

// NOTE: A folder the function accepts is not read, with all it holds.
type SkipFunc func(directory string) bool

// NOTE: The files of a folder are listed first and visited in the order the function gives them;
// the files of an archive are visited in the order of the archive.
type OrderFunc func(names []string) []string

type FreeFunc func() // NOTE: Always call returned FreeFunc with defer.

type Kind int

type signature struct {
	offset int
	magic  string
	kind   Kind
}

type walker struct {
	visitFunc VisitFunc
	skipFunc  SkipFunc
	orderFunc OrderFunc
}

const (
	KindFile Kind = iota
	KindZip
	KindGzip
	KindBzip2
	KindTar
	KindSevenZip
	KindRar
	KindXz
	KindZstd
	KindLz4
	KindLzip
	KindCompress
	KindCab
	KindCpio
	KindAr
	KindXar
	KindLha
	KindWarc
)

const (
	MaxDepth   = 4
	BufferSize = 1 << 16
	MagicSize  = 512
	TarMagic   = 257
)

var signatures = []signature{{0, "PK\x03\x04", KindZip}, {0, "PK\x05\x06", KindZip},
	{0, "7z\xbc\xaf\x27\x1c", KindSevenZip}, {0, "\x1f\x8b", KindGzip}, {0, "BZh", KindBzip2},
	{TarMagic, "ustar", KindTar}, {0, "Rar!\x1a\x07", KindRar}, {0, "\xfd7zXZ\x00", KindXz},
	{0, "\x28\xb5\x2f\xfd", KindZstd}, {0, "\x04\x22\x4d\x18", KindLz4}, {0, "LZIP", KindLzip},
	{0, "\x1f\x9d", KindCompress}, {0, "MSCF\x00\x00\x00\x00", KindCab}, {0, "070707", KindCpio},
	{0, "070701", KindCpio}, {0, "070702", KindCpio}, {0, "\xc7\x71", KindCpio},
	{0, "\x71\xc7", KindCpio}, {0, "!<arch>\n", KindAr}, {0, "xar!", KindXar},
	{2, "-lh", KindLha}, {0, "WARC/", KindWarc}}

var extensions = [][2]string{{".tgz", ".tar"}, {".tbz2", ".tar"}, {".tbz", ".tar"},
	{".txz", ".tar"}, {".tzst", ".tar"}, {".tlz", ".tar"}, {".taz", ".tar"}, {".gz", ""},
	{".bz2", ""}, {".xz", ""}, {".zst", ""}, {".lz4", ""}, {".lz", ""}, {".z", ""},
	{".zip", ""}, {".7z", ""}, {".rar", ""}, {".tar", ""}, {".cab", ""}, {".cpio", ""},
	{".ar", ""}, {".xar", ""}, {".lha", ""}, {".lzh", ""}, {".warc", ""}}

func NilFreeFunc() {
}

func Walk(root string, visitFunc VisitFunc) error {
	if err := internalWalk(root, visitFunc, nil, nil); err != nil {
		return fmt.Errorf("walker.Walk failed: %w", err)
	}
	return nil
}

func WalkSkipping(root string, visitFunc VisitFunc, skipFunc SkipFunc) error {
	if err := internalWalk(root, visitFunc, skipFunc, nil); err != nil {
		return fmt.Errorf("walker.WalkSkipping failed: %w", err)
	}
	return nil
}

func WalkOrdered(root string, visitFunc VisitFunc, skipFunc SkipFunc, orderFunc OrderFunc) error {
	if err := internalWalk(root, visitFunc, skipFunc, orderFunc); err != nil {
		return fmt.Errorf("walker.WalkOrdered failed: %w", err)
	}
	return nil
}

func internalWalk(root string, visitFunc VisitFunc, skipFunc SkipFunc,
	orderFunc OrderFunc) error {
	state := &walker{visitFunc: visitFunc, skipFunc: skipFunc, orderFunc: orderFunc}
	if info, err := os.Stat(root); err != nil {
		return fmt.Errorf("failed to stat '%v': %w", root, err)
	} else if info.IsDir() {
		return state.walkDirectory(root)
	} else {
		return state.walkPath(root, filepath.Base(root))
	}
}

func IsArchive(name string) bool {
	name = strings.ToLower(name)
	for _, pair := range extensions {
		if strings.HasSuffix(name, pair[0]) {
			return true
		}
	}
	return false
}

func Detect(head []byte) Kind {
	for _, item := range signatures {
		if len(head) >= item.offset+len(item.magic) &&
			bytes.HasPrefix(head[item.offset:], []byte(item.magic)) {
			return item.kind
		}
	}
	return KindFile
}

func innerName(name string) string {
	lower := strings.ToLower(name)
	for _, pair := range extensions[:13] {
		if strings.HasSuffix(lower, pair[0]) {
			return name[:len(name)-len(pair[0])] + pair[1]
		}
	}
	return name
}

func hidden(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") || part == "__MACOSX" {
			return true
		}
	}
	return false
}

func (self *walker) walkDirectory(root string) error {
	if self.orderFunc == nil {
		return self.eachFile(root, self.walkPath)
	}
	names := []string{}
	if err := self.eachFile(root, func(source, name string) error {
		names = append(names, name)
		return nil
	}); err != nil {
		return err
	}
	for _, name := range self.orderFunc(names) {
		if err := self.walkPath(filepath.Join(root, filepath.FromSlash(name)), name); err != nil {
			return err
		}
	}
	return nil
}

func (self *walker) eachFile(root string, fileFunc func(source, name string) error) error {
	return filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("failed to read '%v': %w", current, err)
		} else if current != root && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		} else if entry.IsDir() && self.skipFunc != nil && self.skipFunc(current) {
			return filepath.SkipDir
		} else if !entry.Type().IsRegular() {
			return nil
		} else if relative, err := filepath.Rel(root, current); err != nil {
			return fmt.Errorf("failed to resolve '%v': %w", current, err)
		} else {
			return fileFunc(current, filepath.ToSlash(relative))
		}
	})
}

func (self *walker) walkPath(source, name string) error {
	file, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("failed to open '%v': %w", source, err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat '%v': %w", source, err)
	}
	return self.walkStream(name, info.Size(), file, file, 0)
}

func (self *walker) walkStream(name string, size int64, reader io.Reader, file *os.File,
	depth int) error {
	buffered := bufio.NewReaderSize(reader, BufferSize)
	head, err := buffered.Peek(MagicSize)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return fmt.Errorf("failed to read '%v': %w", name, err)
	} else if kind := Detect(head); kind != KindFile && depth < MaxDepth {
		return self.walkArchive(name, kind, size, buffered, file, depth)
	}
	return self.visit(name, size, buffered)
}

func (self *walker) visit(name string, size int64, reader *bufio.Reader) error {
	if err := self.visitFunc(&File{Path: name, Size: size, Reader: reader}); err != nil {
		return fmt.Errorf("failed to process '%v': %w", name, err)
	}
	return nil
}

func (self *walker) spool(name string, kind Kind, reader io.Reader, depth int) error {
	temporary, err := os.CreateTemp("", "metabox-*.archive")
	if err != nil {
		return fmt.Errorf("failed to create temporary file for '%v': %w", name, err)
	}
	defer func() { _ = os.Remove(temporary.Name()) }()
	defer func() { _ = temporary.Close() }()
	if size, err := io.Copy(temporary, reader); err != nil {
		return fmt.Errorf("failed to copy '%v': %w", name, err)
	} else if _, err = temporary.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("failed to rewind '%v': %w", name, err)
	} else {
		return self.walkArchive(name, kind, size, bufio.NewReaderSize(temporary, BufferSize),
			temporary, depth)
	}
}
