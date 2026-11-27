package log

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

type Level int

type Logger interface {
	Debug(format string, arguments ...any)
	Enabled(level Level) bool
	Error(format string, arguments ...any)
	Info(format string, arguments ...any)
	Panic(format string, arguments ...any)
	Warn(format string, arguments ...any)
}

type NilLogger struct {
}

type writerLogger struct {
	mutex  sync.Mutex
	writer io.Writer
	level  Level
	buffer []byte
}

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelPanic
	LevelOff
)

const TimeLayout = "2006-01-02 15:04:05.000"

var (
	_ Logger = NilLogger{}
	_ Logger = &writerLogger{}
)

var levelNames = [...]string{"DEBUG", "INFO", "WARN", "ERROR", "PANIC", "OFF"}

func NewLogger(writer io.Writer, level Level) Logger {
	return &writerLogger{writer: writer, level: level}
}

func ParseLevel(name string) (Level, error) {
	for index, known := range levelNames {
		if strings.EqualFold(name, known) {
			return Level(index), nil
		}
	}
	return LevelOff, fmt.Errorf("unknown log level '%v'", name)
}

func (self Level) String() string {
	if self < LevelDebug || self > LevelOff {
		return fmt.Sprintf("LEVEL(%v)", int(self))
	}
	return levelNames[self]
}

func (self NilLogger) Debug(format string, arguments ...any) {
}

func (self NilLogger) Enabled(level Level) bool {
	return false
}

func (self NilLogger) Error(format string, arguments ...any) {
}

func (self NilLogger) Info(format string, arguments ...any) {
}

func (self NilLogger) Panic(format string, arguments ...any) {
	// NOTE: Panic means that the caller cannot continue, so it panics without a writer too.
	panic(fmt.Sprintf(format, arguments...))
}

func (self NilLogger) Warn(format string, arguments ...any) {
}

func (self *writerLogger) Debug(format string, arguments ...any) {
	self.write(LevelDebug, format, arguments)
}

func (self *writerLogger) Enabled(level Level) bool {
	return level >= self.level && level < LevelOff
}

func (self *writerLogger) Error(format string, arguments ...any) {
	self.write(LevelError, format, arguments)
}

func (self *writerLogger) Info(format string, arguments ...any) {
	self.write(LevelInfo, format, arguments)
}

func (self *writerLogger) Panic(format string, arguments ...any) {
	self.write(LevelPanic, format, arguments)
	panic(fmt.Sprintf(format, arguments...))
}

func (self *writerLogger) Warn(format string, arguments ...any) {
	self.write(LevelWarn, format, arguments)
}

func (self *writerLogger) write(level Level, format string, arguments []any) {
	if !self.Enabled(level) {
		return
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	buffer := time.Now().AppendFormat(self.buffer[:0], TimeLayout)
	buffer = append(buffer, ' ')
	buffer = append(buffer, levelNames[level]...)
	buffer = append(buffer, ' ')
	buffer = fmt.Appendf(buffer, format, arguments...)
	buffer = append(buffer, '\n')
	self.buffer = buffer
	// NOTE: A logger has nowhere to report its own write error.
	_, _ = self.writer.Write(buffer)
}
