package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/flate"
	"github.com/klauspost/compress/s2"
	"github.com/klauspost/compress/zstd"
	"github.com/pierrec/lz4/v4"
	"github.com/ulikunitz/xz/lzma"
)

type goCodec struct {
	name       string
	encodeFunc func(target, source []byte) ([]byte, error)
	decodeFunc func(target, source []byte) ([]byte, error)
}

type goCodecSpec struct {
	name     string
	program  bool // NOTE: Packs with the zstd program (C), unpacks in Go.
	makeFunc func(options options) (goCodec, error)
}

const BrotliWindow = 22

func goCodecSpecs() []goCodecSpec {
	return []goCodecSpec{
		{name: "s2-fastest", makeFunc: s2Codec(s2.Encode)},
		{name: "s2-better", makeFunc: s2Codec(s2.EncodeBetter)},
		{name: "s2-best", makeFunc: s2Codec(s2.EncodeBest)},
		{name: "zstd-fastest", makeFunc: zstdCodec(zstd.SpeedFastest)},
		{name: "zstd-default", makeFunc: zstdCodec(zstd.SpeedDefault)},
		{name: "zstd-better", makeFunc: zstdCodec(zstd.SpeedBetterCompression)},
		{name: "zstd-best", makeFunc: zstdCodec(zstd.SpeedBestCompression)},
		{name: "zstd-c19", program: true, makeFunc: zstdProgramCodec(19)},
		{name: "zstd-c22", program: true, makeFunc: zstdProgramCodec(22)},
		{name: "lz4", makeFunc: lz4Codec(lz4.Fast)},
		{name: "lz4-hc9", makeFunc: lz4Codec(lz4.Level9)},
		{name: "brotli-5", makeFunc: brotliCodec(5)},
		{name: "brotli-9", makeFunc: brotliCodec(9)},
		{name: "deflate-1", makeFunc: deflateCodec(flate.BestSpeed)},
		{name: "deflate-9", makeFunc: deflateCodec(flate.BestCompression)},
		{name: "lzma", makeFunc: lzmaCodec},
	}
}

func goCodecNames() []string {
	result := []string{}
	for _, spec := range goCodecSpecs() {
		result = append(result, spec.name)
	}
	return result
}

func findGoCodec(name string) (goCodecSpec, bool) {
	for _, spec := range goCodecSpecs() {
		if spec.name == name {
			return spec, true
		}
	}
	return goCodecSpec{}, false
}

func s2Codec(encodeFunc func(target, source []byte) []byte) func(options) (goCodec, error) {
	return func(options options) (goCodec, error) {
		return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
			return encodeFunc(target[:cap(target)], source), nil
		}, decodeFunc: func(target, source []byte) ([]byte, error) {
			return s2.Decode(target, source)
		}}, nil
	}
}

func zstdCodec(level zstd.EncoderLevel) func(options) (goCodec, error) {
	return func(options options) (goCodec, error) {
		encoder, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(level),
			zstd.WithEncoderConcurrency(1), zstd.WithZeroFrames(true))
		if err != nil {
			return goCodec{}, fmt.Errorf("failed to make zstd encoder: %w", err)
		}
		decoder, err := newZstdDecoder()
		if err != nil {
			return goCodec{}, err
		}
		return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
			return encoder.EncodeAll(source, target[:0]), nil
		}, decodeFunc: decoder}, nil
	}
}

// NOTE: The decoder of go-series: Go with assembler; it reads frames of every zstd level.
func newZstdDecoder() (func(target, source []byte) ([]byte, error), error) {
	decoder, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(2))
	if err != nil {
		return nil, fmt.Errorf("failed to make zstd decoder: %w", err)
	}
	return func(target, source []byte) ([]byte, error) {
		return decoder.DecodeAll(source, target[:0])
	}, nil
}

func zstdProgramCodec(level int) func(options) (goCodec, error) {
	return func(options options) (goCodec, error) {
		decoder, err := newZstdDecoder()
		if err != nil {
			return goCodec{}, err
		}
		return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
			command := exec.Command(options.zstd, "-q", "-c", "--ultra",
				"-"+strconv.Itoa(level))
			var output, remarks bytes.Buffer
			command.Stdin, command.Stdout, command.Stderr = bytes.NewReader(source), &output,
				&remarks
			if err := command.Run(); err != nil {
				return nil, fmt.Errorf("failed to run '%v': %w %v", options.zstd, err,
					strings.TrimSpace(remarks.String()))
			}
			return append(target[:0], output.Bytes()...), nil
		}, decodeFunc: decoder}, nil
	}
}

func lz4Codec(level lz4.CompressionLevel) func(options) (goCodec, error) {
	return func(options options) (goCodec, error) {
		return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
			target = target[:cap(target)]
			if bound := lz4.CompressBlockBound(len(source)); len(target) < bound {
				target = make([]byte, bound)
			}
			var count int
			var err error
			if level == lz4.Fast {
				count, err = lz4.CompressBlock(source, target, nil)
			} else {
				count, err = lz4.CompressBlockHC(source, target, level, nil, nil)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to compress lz4 block: %w", err)
			} else if count == 0 {
				return nil, errors.New("lz4 block is not compressible")
			}
			return target[:count], nil
		}, decodeFunc: func(target, source []byte) ([]byte, error) {
			count, err := lz4.UncompressBlock(source, target)
			return target[:count], err
		}}, nil
	}
}

func brotliCodec(quality int) func(options) (goCodec, error) {
	return func(options options) (goCodec, error) {
		reader, input := brotli.NewReader(nil), bytes.NewReader(nil)
		return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
			output := bytes.NewBuffer(target[:0])
			writer := brotli.NewWriterOptions(output, brotli.WriterOptions{Quality: quality,
				LGWin: BrotliWindow})
			if _, err := writer.Write(source); err != nil {
				return nil, fmt.Errorf("failed to write brotli stream: %w", err)
			} else if err = writer.Close(); err != nil {
				return nil, fmt.Errorf("failed to close brotli stream: %w", err)
			}
			return output.Bytes(), nil
		}, decodeFunc: func(target, source []byte) ([]byte, error) {
			input.Reset(source)
			if err := reader.Reset(input); err != nil {
				return nil, fmt.Errorf("failed to reset brotli reader: %w", err)
			}
			return readFull(reader, target)
		}}, nil
	}
}

func deflateCodec(level int) func(options) (goCodec, error) {
	return func(options options) (goCodec, error) {
		input := bytes.NewReader(nil)
		reader := flate.NewReader(input)
		return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
			output := bytes.NewBuffer(target[:0])
			writer, err := flate.NewWriter(output, level)
			if err != nil {
				return nil, fmt.Errorf("failed to make deflate writer: %w", err)
			} else if _, err = writer.Write(source); err != nil {
				return nil, fmt.Errorf("failed to write deflate stream: %w", err)
			} else if err = writer.Close(); err != nil {
				return nil, fmt.Errorf("failed to close deflate stream: %w", err)
			}
			return output.Bytes(), nil
		}, decodeFunc: func(target, source []byte) ([]byte, error) {
			input.Reset(source)
			if err := reader.(flate.Resetter).Reset(input, nil); err != nil {
				return nil, fmt.Errorf("failed to reset deflate reader: %w", err)
			}
			return readFull(reader, target)
		}}, nil
	}
}

func lzmaCodec(options options) (goCodec, error) {
	input := bytes.NewReader(nil)
	return goCodec{encodeFunc: func(target, source []byte) ([]byte, error) {
		output := bytes.NewBuffer(target[:0])
		config := lzma.WriterConfig{DictCap: max(options.pageSize, lzma.MinDictCap),
			Size: int64(len(source))}
		writer, err := config.NewWriter(output)
		if err != nil {
			return nil, fmt.Errorf("failed to make lzma writer: %w", err)
		} else if _, err = writer.Write(source); err != nil {
			return nil, fmt.Errorf("failed to write lzma stream: %w", err)
		} else if err = writer.Close(); err != nil {
			return nil, fmt.Errorf("failed to close lzma stream: %w", err)
		}
		return output.Bytes(), nil
	}, decodeFunc: func(target, source []byte) ([]byte, error) {
		input.Reset(source)
		reader, err := lzma.NewReader(input)
		if err != nil {
			return nil, fmt.Errorf("failed to make lzma reader: %w", err)
		}
		return readFull(reader, target)
	}}, nil
}

func readFull(reader io.Reader, target []byte) ([]byte, error) {
	if count, err := io.ReadFull(reader, target); err != nil {
		return nil, fmt.Errorf("failed to read %v bytes (%v read): %w", len(target), count, err)
	}
	return target, nil
}
