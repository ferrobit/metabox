package walker

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/bzip2"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/bodgit/sevenzip"
)

func (self *walker) walkArchive(name string, kind Kind, size int64, reader *bufio.Reader,
	file *os.File, depth int) error {
	switch kind {
	case KindZip, KindSevenZip:
		if file == nil {
			return self.spool(name, kind, reader, depth)
		}
		return self.walkIndexed(name, kind, file, size, depth)
	case KindGzip:
		if inflated, err := gzip.NewReader(reader); err != nil {
			return fmt.Errorf("failed to open gzip '%v': %w", name, err)
		} else {
			defer inflated.Close()
			return self.walkStream(innerName(name), -1, inflated, nil, depth+1)
		}
	case KindBzip2:
		return self.walkStream(innerName(name), -1, bzip2.NewReader(reader), nil, depth+1)
	case KindTar:
		return self.walkTar(name, tar.NewReader(reader), depth)
	}
	return self.visit(name, size, reader)
}

func (self *walker) walkIndexed(name string, kind Kind, at io.ReaderAt, size int64,
	depth int) error {
	if kind == KindSevenZip {
		if archive, err := sevenzip.NewReader(at, size); err != nil {
			return fmt.Errorf("failed to open archive '%v': %w", name, err)
		} else {
			return self.walkSevenZip(name, archive, depth)
		}
	} else if archive, err := zip.NewReader(at, size); err != nil {
		return fmt.Errorf("failed to open archive '%v': %w", name, err)
	} else {
		return self.walkZip(name, archive, depth)
	}
}

func (self *walker) walkSevenZip(name string, archive *sevenzip.Reader, depth int) error {
	// NOTE: Solid archives decode fastest in their own order, so members are not sorted.
	for _, file := range archive.File {
		if member := strings.ReplaceAll(file.Name, `\`, "/"); file.FileInfo().IsDir() ||
			hidden(member) {
			continue
		} else if err := self.walkSevenZipMember(name, member, file, depth); err != nil {
			return err
		}
	}
	return nil
}

func (self *walker) walkSevenZipMember(name, member string, file *sevenzip.File,
	depth int) error {
	reader, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open '%v' in '%v': %w", member, name, err)
	}
	defer reader.Close()
	return self.walkStream(path.Join(name, member), int64(file.UncompressedSize), reader, nil,
		depth+1)
}

func (self *walker) walkTar(name string, archive *tar.Reader, depth int) error {
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to read archive '%v': %w", name, err)
		} else if header.Typeflag != tar.TypeReg || hidden(header.Name) {
			continue
		} else if err = self.walkStream(path.Join(name, header.Name), header.Size, archive, nil,
			depth+1); err != nil {
			return err
		}
	}
}

func (self *walker) walkZip(name string, archive *zip.Reader, depth int) error {
	for _, file := range archive.File {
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
