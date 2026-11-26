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
	"testing"

	"github.com/stretchr/testify/require"
)

const bzip2Data = "\x42\x5a\x68\x39\x31\x41\x59\x26\x53\x59\x16\x05\x15\x4b\x00\x00\x04\x49" +
	"\x00\x00\x10\x30\x00\x02\x25\x20\x00\x31\x0c\x00\x94\x68\x7a\x92\x60\x89\xc2\x78\xbb\x92" +
	"\x29\xc2\x84\x80\xb0\x28\xaa\x58"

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
		require.Equal(t, "data.tar/folder/audjpy.zip/a.csv", order[1])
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
		}), "failed to open ZIP 'nested.tar/bad.zip'")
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
		defer os.Chmod(filepath.Join(directory, "inner"), 0o755)
		if os.Getuid() != 0 {
			require.Error(t, Walk(directory, func(file *File) error {
				return nil
			}))
		}
	}
}

func TestIsArchive_Names(t *testing.T) {
	require.True(t, IsArchive("A.ZIP"))
	require.True(t, IsArchive("data.tar.gz"))
	require.True(t, IsArchive("x.tbz2"))
	require.False(t, IsArchive("ticks.csv"))
	require.Equal(t, KindFile, Detect(nil))
	require.Equal(t, "a.tar", innerName("a.tgz"))
	require.Equal(t, "a.csv", innerName("a.csv.GZ"))
	require.Equal(t, "a", innerName("a"))
}
