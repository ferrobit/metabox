package walker

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"
)

const bzip2Data = "\x42\x5a\x68\x39\x31\x41\x59\x26\x53\x59\x16\x05\x15\x4b\x00\x00\x04\x49" +
	"\x00\x00\x10\x30\x00\x02\x25\x20\x00\x31\x0c\x00\x94\x68\x7a\x92\x60\x89\xc2\x78\xbb\x92" +
	"\x29\xc2\x84\x80\xb0\x28\xaa\x58"

const sevenZipData = "\x37\x7a\xbc\xaf\x27\x1c\x00\x04\x45\xf9\xb9\x14\xa4\x00\x00\x00\x00\x00" +
	"\x00\x00\x16\x00\x00\x00\x00\x00\x00\x00\xbd\x03\x42\x47\xe0\x00\x1a\x00\x17\x5d\x00\x39" +
	"\x99\x4b\x32\xe9\x3e\xb0\xc9\xbc\x73\x03\xdb\x0f\x80\x74\x0b\xbb\x20\xb7\x87\x0b\x00" +
	"\x00\x00\xe0\x00\xbc\x00\x7d\x5d\x00\x00\x81\x33\x07\xae\x0f\xcf\xfc\xf0\x6c\x0f\xd4" +
	"\x6a\x5e\x7d\xe5\xd7\xdd\x08\x3d\x79\x38\xa4\xbf\x29\xd8\x95\x70\x0e\x8d\x14\x84\xb9" +
	"\x67\x81\xe1\xde\x26\xf8\xff\x4f\x66\xdd\x8b\x78\xce\x8e\x01\x40\xe8\xe3\x91\x22\xb3" +
	"\xa9\x79\xf8\x5d\xa2\x70\xe8\x50\xe1\x0f\xa6\x45\xcc\xec\x2b\x0b\x79\x1e\x66\x6e\x75" +
	"\x2c\x69\x49\xb0\xa5\x5b\x96\x20\x15\x07\xa6\x93\xd8\x0c\x5b\x05\x22\x58\xdd\x74\x0b" +
	"\xe4\x2b\x3f\x50\x89\xeb\xbb\xa3\x36\xd8\x0a\x3a\xc9\x6d\x9b\x5d\x0d\x23\x4f\xf7\x1f" +
	"\xb4\xd6\x7d\x90\x66\x00\x00\x00\x00\x17\x06\x1f\x01\x09\x80\x85\x00\x07\x0b\x01\x00" +
	"\x01\x21\x21\x01\x18\x0c\x80\xbd\x00\x00"

func makeZip(t *testing.T, files map[string]string, order []string) []byte {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range order {
		writer, err := archive.Create(name)
		require.NoError(t, err)
		_, err = writer.Write([]byte(files[name]))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	return buffer.Bytes()
}

func makeTarGzip(t *testing.T, names []string, contents [][]byte) []byte {
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	archive := tar.NewWriter(compressed)
	require.NoError(t, archive.WriteHeader(&tar.Header{Name: "folder/", Typeflag: tar.TypeDir,
		Mode: 0o755}))
	for index, name := range names {
		require.NoError(t, archive.WriteHeader(&tar.Header{Name: name, Mode: 0o644,
			Size: int64(len(contents[index])), Typeflag: tar.TypeReg}))
		_, err := archive.Write(contents[index])
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	require.NoError(t, compressed.Close())
	return buffer.Bytes()
}

func gzipData(t *testing.T, data string) []byte {
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	_, err := compressed.Write([]byte(data))
	require.NoError(t, err)
	require.NoError(t, compressed.Close())
	return buffer.Bytes()
}

func zstdData(t *testing.T, data []byte) []byte {
	var buffer bytes.Buffer
	compressed, err := zstd.NewWriter(&buffer)
	require.NoError(t, err)
	_, err = compressed.Write(data)
	require.NoError(t, err)
	require.NoError(t, compressed.Close())
	return buffer.Bytes()
}

func collect(t *testing.T, root string) map[string]string {
	result := map[string]string{}
	require.NoError(t, Walk(root, func(file *File) error {
		data, err := io.ReadAll(file.Reader)
		require.NoError(t, err)
		if file.Size >= 0 {
			require.Equal(t, file.Size, int64(len(data)), file.Path)
		}
		result[file.Path] = string(data)
		return nil
	}))
	return result
}

func TestWalkOrdered_Names(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"b/two.csv", "a/one.csv", "a/three.csv", "base/series.toml"} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "pairs.zip"), makeZip(t,
		map[string]string{"z.csv": "z", "y.csv": "y"}, []string{"z.csv", "y.csv"}), 0o644))
	skipFunc := func(directory string) bool {
		return filepath.Base(directory) == "base"
	}
	{
		listed, files := []string{}, []string{}
		require.NoError(t, WalkOrdered(root, func(file *File) error {
			files = append(files, file.Path)
			return nil
		}, skipFunc, func(names []string) []string {
			listed = slices.Clone(names)
			slices.Reverse(names)
			return names
		}))
		require.Equal(t, []string{"a/one.csv", "a/three.csv", "b/two.csv", "pairs.zip"}, listed)
		require.Equal(t, []string{"pairs.zip/z.csv", "pairs.zip/y.csv", "b/two.csv", "a/three.csv",
			"a/one.csv"}, files)
	}
	{
		files := []string{}
		require.NoError(t, WalkOrdered(filepath.Join(root, "pairs.zip"), func(file *File) error {
			files = append(files, file.Path)
			return nil
		}, skipFunc, func(names []string) []string {
			return nil
		}))
		require.Equal(t, []string{"pairs.zip/z.csv", "pairs.zip/y.csv"}, files)
		require.ErrorContains(t, WalkOrdered(filepath.Join(root, "missing"), func(file *File) error {
			return nil
		}, skipFunc, nil), "walker.WalkOrdered failed")
	}
}

func TestWalkSkipping_Folders(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"eurusd/plain.csv", "base/series.toml", "base/00000001",
		"deep/inner/base/series.toml", "deep/inner/data.csv"} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o644))
	}
	skipped := []string{}
	skipFunc := func(directory string) bool {
		_, err := os.Stat(filepath.Join(directory, "series.toml"))
		if err == nil {
			skipped = append(skipped, directory)
		}
		return err == nil
	}
	{
		files := []string{}
		require.NoError(t, WalkSkipping(root, func(file *File) error {
			files = append(files, file.Path)
			return nil
		}, skipFunc))
		require.Equal(t, []string{"deep/inner/data.csv", "eurusd/plain.csv"}, files)
		require.Equal(t, []string{filepath.Join(root, "base"),
			filepath.Join(root, "deep", "inner", "base")}, skipped)
	}
	{
		count := 0
		require.NoError(t, WalkSkipping(filepath.Join(root, "base"), func(file *File) error {
			count++
			return nil
		}, skipFunc))
		require.Zero(t, count)
		require.NoError(t, WalkSkipping(filepath.Join(root, "eurusd", "plain.csv"),
			func(file *File) error {
				count++
				return nil
			}, skipFunc))
		require.Equal(t, 1, count)
		require.ErrorContains(t, WalkSkipping(filepath.Join(root, "missing"),
			func(file *File) error {
				return nil
			}, skipFunc), "walker.WalkSkipping failed")
	}
}

func TestWalk_Directory(t *testing.T) {
	root := t.TempDir()
	inner := makeZip(t, map[string]string{"b.csv": "zip b", "a.csv": "zip a", "dir/": ""},
		[]string{"b.csv", "dir/", "a.csv"})
	nested := makeTarGzip(t, []string{"folder/audjpy.zip", "folder/.hidden.csv", "folder/x.csv.gz",
		"folder/y.txt.bz2"}, [][]byte{inner, []byte("hidden"), gzipData(t, "gz x"),
		[]byte(bzip2Data)})
	require.NoError(t, os.MkdirAll(filepath.Join(root, "audjpy"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".git"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "audjpy", "plain.csv"), []byte("plain"),
		0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".git", "config"), []byte("x"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "data.tar.gz"), nested, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "pairs.zip"), inner, 0o644))
	require.NoError(t, os.Symlink(filepath.Join(root, "pairs.zip"), filepath.Join(root, "link.zip")))
	{
		files := collect(t, root)
		require.Equal(t, map[string]string{
			"audjpy/plain.csv":                 "plain",
			"data.tar/folder/audjpy.zip/a.csv": "zip a",
			"data.tar/folder/audjpy.zip/b.csv": "zip b",
			"data.tar/folder/x.csv":            "gz x",
			"data.tar/folder/y.txt":            "line1\nline2\n",
			"pairs.zip/a.csv":                  "zip a",
			"pairs.zip/b.csv":                  "zip b",
		}, files)
	}
	{
		files := collect(t, filepath.Join(root, "pairs.zip"))
		require.Equal(t, map[string]string{"pairs.zip/a.csv": "zip a", "pairs.zip/b.csv": "zip b"},
			files)
	}
	{
		order := []string{}
		require.NoError(t, Walk(root, func(file *File) error {
			order = append(order, file.Path)
			return nil
		}))
		require.Equal(t, "audjpy/plain.csv", order[0])
		require.Equal(t, "data.tar/folder/audjpy.zip/b.csv", order[1])
	}
	{
		stop := errors.New("stop")
		err := Walk(root, func(file *File) error {
			return stop
		})
		require.ErrorIs(t, err, stop)
		require.ErrorContains(t, err, "failed to process 'audjpy/plain.csv'")
	}
}

func TestWalk_Errors(t *testing.T) {
	root := t.TempDir()
	{
		require.Error(t, Walk(filepath.Join(root, "missing"), func(file *File) error {
			return nil
		}))
	}
	for name, data := range map[string][]byte{"bad.zip": []byte("PK\x03\x04broken"),
		"bad.gz": {0x1f, 0x8b, 0}, "bad.tar": append(make([]byte, TarMagic),
			[]byte("ustar\x00broken")...), "bad.bz2": []byte("BZh9garbage")} {
		path := filepath.Join(root, name)
		require.NoError(t, os.WriteFile(path, data, 0o644))
		require.Error(t, Walk(path, func(file *File) error {
			_, err := io.ReadAll(file.Reader)
			return err
		}), name)
	}
	{
		path := filepath.Join(root, "nested.tar.gz")
		require.NoError(t, os.WriteFile(path, makeTarGzip(t, []string{"bad.zip"},
			[][]byte{[]byte("PK\x03\x04broken")}), 0o644))
		require.ErrorContains(t, Walk(path, func(file *File) error {
			return nil
		}), "archive 'nested.tar/bad.zip'")
	}
	{
		path := filepath.Join(root, "deep.gz")
		data := []byte("deep")
		for range MaxDepth + 1 {
			data = gzipData(t, string(data))
		}
		require.NoError(t, os.WriteFile(path, data, 0o644))
		count := 0
		require.NoError(t, Walk(path, func(file *File) error {
			count++
			require.Equal(t, "deep", file.Path)
			return nil
		}))
		require.Equal(t, 1, count)
	}
	{
		directory := filepath.Join(root, "locked")
		require.NoError(t, os.MkdirAll(filepath.Join(directory, "inner"), 0o755))
		require.NoError(t, os.Chmod(filepath.Join(directory, "inner"), 0))
		defer func() { require.NoError(t, os.Chmod(filepath.Join(directory, "inner"), 0o755)) }()
		if os.Getuid() != 0 {
			require.Error(t, Walk(directory, func(file *File) error {
				return nil
			}))
		}
	}
}

func TestWalk_Formats(t *testing.T) {
	root := t.TempDir()
	archive := makeTarGzip(t, []string{"folder/a.csv", "folder/b.csv.zst"},
		[][]byte{[]byte("tar a"), zstdData(t, []byte("zst b"))})
	inflated, err := gzip.NewReader(bytes.NewReader(archive))
	require.NoError(t, err)
	plain, err := io.ReadAll(inflated)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "data.tar.zst"), zstdData(t, plain),
		0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "ticks.csv.zst"),
		zstdData(t, []byte("zst ticks")), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "notes.tzst"), zstdData(t, plain), 0o644))
	files := collect(t, root)
	require.Equal(t, map[string]string{
		"data.tar/folder/a.csv":  "tar a",
		"data.tar/folder/b.csv":  "zst b",
		"notes.tar/folder/a.csv": "tar a",
		"notes.tar/folder/b.csv": "zst b",
		"ticks.csv":              "zst ticks",
	}, files)
}

func TestWalk_SevenZip(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "pairs.7z"), []byte(sevenZipData), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "data.tar.gz"),
		makeTarGzip(t, []string{"folder/pairs.7z"}, [][]byte{[]byte(sevenZipData)}), 0o644))
	{
		order := []string{}
		require.NoError(t, Walk(filepath.Join(root, "pairs.7z"), func(file *File) error {
			order = append(order, file.Path)
			return nil
		}))
		require.Equal(t, []string{"pairs.7z/b.csv", "pairs.7z/dir/c.csv", "pairs.7z/a.csv"}, order)
	}
	{
		files := collect(t, root)
		require.Equal(t, map[string]string{
			"data.tar/folder/pairs.7z/a.csv":     "seven a",
			"data.tar/folder/pairs.7z/b.csv":     "seven b",
			"data.tar/folder/pairs.7z/dir/c.csv": "seven c",
			"pairs.7z/a.csv":                     "seven a",
			"pairs.7z/b.csv":                     "seven b",
			"pairs.7z/dir/c.csv":                 "seven c",
		}, files)
	}
	{
		stop := errors.New("stop")
		err := Walk(filepath.Join(root, "pairs.7z"), func(file *File) error {
			return stop
		})
		require.ErrorIs(t, err, stop)
	}
	{
		path := filepath.Join(root, "bad.7z")
		require.NoError(t, os.WriteFile(path, []byte(sevenZipData[:40]), 0o644))
		require.ErrorContains(t, Walk(path, func(file *File) error {
			return nil
		}), "archive 'bad.7z'")
	}
}

func TestIsArchive_Names(t *testing.T) {
	require.True(t, IsArchive("A.ZIP"))
	require.True(t, IsArchive("data.tar.gz"))
	require.True(t, IsArchive("x.tbz2"))
	require.True(t, IsArchive("ticks.7Z"))
	require.True(t, IsArchive("ticks.csv.zst"))
	require.Equal(t, KindRar, Detect([]byte("Rar!\x1a\x07\x01\x00")))
	require.Equal(t, KindLha, Detect([]byte("xx-lh5-")))
	require.Equal(t, "a.tar", innerName("a.txz"))
	require.Equal(t, KindSevenZip, Detect([]byte(sevenZipData)))
	require.False(t, IsArchive("ticks.csv"))
	require.Equal(t, KindFile, Detect(nil))
	require.Equal(t, "a.tar", innerName("a.tgz"))
	require.Equal(t, "a.csv", innerName("a.csv.GZ"))
	require.Equal(t, "a", innerName("a"))
}
