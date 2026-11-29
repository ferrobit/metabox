package download

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckZip_Files(t *testing.T) {
	folder := t.TempDir()
	write := func(name string, method uint16, text string) string {
		var buffer bytes.Buffer
		writer := zip.NewWriter(&buffer)
		if text != "" {
			file, err := writer.CreateHeader(&zip.FileHeader{Name: "data.csv", Method: method})
			require.NoError(t, err)
			_, err = file.Write([]byte(text))
			require.NoError(t, err)
		}
		require.NoError(t, writer.Close())
		path := filepath.Join(folder, name)
		require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0o644))
		return path
	}
	{
		require.NoError(t, CheckZip(write("good.zip", zip.Deflate, "20120201 000003660,1.3,1.4,0")))
		require.ErrorContains(t, CheckZip(write("empty.zip", zip.Store, "")),
			"zip archive has no files")
		require.ErrorContains(t, CheckZip(filepath.Join(folder, "missing.zip")),
			"failed to open zip archive")
	}
	{
		path := write("damaged.zip", zip.Store, "20120201 000003660,1.3,1.4,0")
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		offset := bytes.Index(data, []byte("20120201"))
		require.Positive(t, offset)
		data[offset] = '3'
		require.NoError(t, os.WriteFile(path, data, 0o644))
		require.ErrorContains(t, CheckZip(path), "failed to read entry: zip: checksum error")
		require.NoError(t, os.WriteFile(path, data[:len(data)/2], 0o644))
		require.ErrorContains(t, CheckZip(path), "failed to open zip archive")
	}
}
