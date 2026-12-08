package download

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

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
		require.ErrorContains(t, CheckZip(path), "failed to read entry")
		require.NoError(t, os.WriteFile(path, data[:len(data)/2], 0o644))
		require.ErrorContains(t, CheckZip(path), "failed to open zip archive")
	}
}

func TestMade_Files(t *testing.T) {
	folder := t.TempDir()
	write := func(name string, times ...time.Time) string {
		var buffer bytes.Buffer
		writer := zip.NewWriter(&buffer)
		for index, moment := range times {
			_, err := writer.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("%v.csv", index),
				Modified: moment})
			require.NoError(t, err)
		}
		require.NoError(t, writer.Close())
		path := filepath.Join(folder, name)
		require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0o644))
		return path
	}
	{
		early := time.Date(2026, 11, 16, 10, 5, 0, 0, time.UTC)
		late := time.Date(2026, 12, 1, 1, 31, 0, 0, time.UTC)
		made, err := Made(write("two.zip", early, late, time.Time{}))
		require.NoError(t, err)
		require.Equal(t, late, made)
	}
	{
		made, err := Made(write("none.zip", time.Time{}))
		require.NoError(t, err)
		require.True(t, made.IsZero())
		_, err = Made(filepath.Join(folder, "missing.zip"))
		require.ErrorContains(t, err, "failed to open zip archive")
	}
}
