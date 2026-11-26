package walker

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type File struct {
	Path   string
	Size   int64
	Reader *bufio.Reader
}

type VisitFunc func(file *File) error

type Kind int

type walker struct {
	visitFunc VisitFunc
}

const (
	KindFile Kind = iota
	KindZip
	KindGzip
	KindBzip2
	KindTar
)

const (
	MaxDepth   = 4
	BufferSize = 1 << 16
	MagicSize  = 512
	TarMagic   = 257
)

func Walk(root string, visitFunc VisitFunc) error {
	state := &walker{visitFunc: visitFunc}
	if info, err := os.Stat(root); err != nil {
		return fmt.Errorf("walker.Walk failed to stat '%v': %w", root, err)
	} else if info.IsDir() {
		if err = state.walkDirectory(root); err != nil {
			return fmt.Errorf("walker.Walk failed: %w", err)
		}
	} else if err = state.walkPath(root, filepath.Base(root)); err != nil {
		return fmt.Errorf("walker.Walk failed: %w", err)
	}
	return nil
}

func IsArchive(name string) bool {
	name = strings.ToLower(name)
	for _, extension := range []string{".zip", ".tar", ".gz", ".tgz", ".bz2", ".tbz2"} {
		if strings.HasSuffix(name, extension) {
			return true
		}
	}
	return false
}

func Detect(head []byte) Kind {
	if bytes.HasPrefix(head, []byte("PK\x03\x04")) || bytes.HasPrefix(head, []byte("PK\x05\x06")) {
		return KindZip
	} else if bytes.HasPrefix(head, []byte{0x1f, 0x8b}) {
		return KindGzip
	} else if bytes.HasPrefix(head, []byte("BZh")) {
		return KindBzip2
	} else if len(head) >= TarMagic+5 && string(head[TarMagic:TarMagic+5]) == "ustar" {
		return KindTar
	}
	return KindFile
}

func innerName(name string) string {
	lower := strings.ToLower(name)
	for _, pair := range [][2]string{{".tgz", ".tar"}, {".tbz2", ".tar"}, {".gz", ""}, {".bz2", ""}} {
		if strings.HasSuffix(lower, pair[0]) {
			return name[:len(name)-len(pair[0])] + pair[1]
		}
	}
	return name
}

func (self *walker) walkDirectory(root string) error {
	return filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("failed to read '%v': %w", current, err)
		} else if current != root && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		} else if !entry.Type().IsRegular() {
			return nil
		} else if relative, err := filepath.Rel(root, current); err != nil {
			return fmt.Errorf("failed to resolve '%v': %w", current, err)
		} else {
			return self.walkPath(current, filepath.ToSlash(relative))
		}
	})
}

func (self *walker) walkPath(source, name string) error {
	file, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("failed to open '%v': %w", source, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat '%v': %w", source, err)
	}
	return self.walkStream(name, info.Size(), file, file, 0)
}

func (self *walker) walkStream(name string, size int64, reader io.Reader, at io.ReaderAt,
	depth int) error {
	buffered := bufio.NewReaderSize(reader, BufferSize)
	head, err := buffered.Peek(MagicSize)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return fmt.Errorf("failed to read '%v': %w", name, err)
	}
	kind := Detect(head)
	if depth >= MaxDepth {
		kind = KindFile
	}
	switch kind {
	case KindZip:
		if at == nil {
			return self.spoolZip(name, buffered, depth)
		} else if archive, err := zip.NewReader(at, size); err != nil {
			return fmt.Errorf("failed to open ZIP '%v': %w", name, err)
		} else {
			return self.walkZip(name, archive, depth)
		}
	case KindGzip:
		if inflated, err := gzip.NewReader(buffered); err != nil {
			return fmt.Errorf("failed to open gzip '%v': %w", name, err)
		} else {
			defer inflated.Close()
			return self.walkStream(innerName(name), -1, inflated, nil, depth+1)
		}
	case KindBzip2:
		return self.walkStream(innerName(name), -1, bzip2.NewReader(buffered), nil, depth+1)
	case KindTar:
		return self.walkTar(name, tar.NewReader(buffered), depth)
	}
	if err := self.visitFunc(&File{Path: name, Size: size, Reader: buffered}); err != nil {
		return fmt.Errorf("failed to process '%v': %w", name, err)
	}
	return nil
}

func (self *walker) walkTar(name string, archive *tar.Reader, depth int) error {
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to read TAR '%v': %w", name, err)
		} else if header.Typeflag != tar.TypeReg || hidden(header.Name) {
			continue
		} else if err = self.walkStream(path.Join(name, header.Name), header.Size, archive, nil,
			depth+1); err != nil {
			return err
		}
	}
}

func (self *walker) walkZip(name string, archive *zip.Reader, depth int) error {
	files := slices.Clone(archive.File)
	slices.SortStableFunc(files, func(left, right *zip.File) int {
		return strings.Compare(left.Name, right.Name)
	})
	for _, file := range files {
		if file.FileInfo().IsDir() || hidden(file.Name) {
			continue
		} else if err := self.walkMember(name, file, depth); err != nil {
			return err
		}
	}
	return nil
}

func (self *walker) walkMember(name string, file *zip.File, depth int) error {
	reader, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open '%v' in '%v': %w", file.Name, name, err)
	}
	defer reader.Close()
	return self.walkStream(path.Join(name, file.Name), int64(file.UncompressedSize64), reader, nil,
		depth+1)
}

func (self *walker) spoolZip(name string, reader io.Reader, depth int) error {
	temporary, err := os.CreateTemp("", "metabox-*.zip")
	if err != nil {
		return fmt.Errorf("failed to create temporary file for '%v': %w", name, err)
	}
	defer os.Remove(temporary.Name())
	defer temporary.Close()
	if size, err := io.Copy(temporary, reader); err != nil {
		return fmt.Errorf("failed to copy '%v': %w", name, err)
	} else if archive, err := zip.NewReader(temporary, size); err != nil {
		return fmt.Errorf("failed to open ZIP '%v': %w", name, err)
	} else {
		return self.walkZip(name, archive, depth)
	}
}

func hidden(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") || part == "__MACOSX" {
			return true
		}
	}
	return false
}
