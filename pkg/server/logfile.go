package server

import (
	"fmt"
	"net/http"
	"strings"
	"sync"

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/log"
)

type logBook struct {
	mutex     sync.Mutex
	file      *log.File
	directory string
	settings  config.LogFile
}

type logRecord struct {
	LogFile  config.LogFile `json:"logFile"`
	Defaults config.LogFile `json:"defaults"`
	Active   string         `json:"active"`
}

type logLine struct {
	Level string `json:"level"`
	Text  string `json:"text"`
}

const WindowSource = "window"

// NOTE: SetLogFile gives the server the log file of metabox with its settings and the folder they
// NOTE: are saved in; the messages of the server and the Output lines of the window go there.
func SetLogFile(directory string, file *log.File, settings config.LogFile) {
	hub.logs.mutex.Lock()
	defer hub.logs.mutex.Unlock()
	hub.logs.file, hub.logs.directory, hub.logs.settings = file, directory, settings
}

func (self *logBook) line(level, source, text string) {
	self.mutex.Lock()
	file := self.file
	self.mutex.Unlock()
	if file != nil {
		file.Line(level, source, text)
	}
}

func (self *logBook) record() logRecord {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := logRecord{LogFile: self.settings, Defaults: config.DefaultLogFile()}
	result.LogFile.Path, result.Defaults.Path = self.settings.File(), config.DefaultLogPath()
	if self.file != nil {
		result.Active = self.file.Path()
	}
	return result
}

// NOTE: apply opens the file of the settings first, so that settings that cannot be written are
// NOTE: not saved.
func (self *logBook) apply(settings config.LogFile) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	normalized, err := settings.Normalize()
	if err != nil {
		return err
	}
	path := ""
	if normalized.Enabled {
		path = normalized.File()
	}
	if self.file != nil {
		if err = self.file.Open(path); err != nil {
			return err
		}
	}
	if normalized, err = config.SaveLogFile(self.directory, normalized); err != nil {
		return err
	}
	self.settings = normalized
	return nil
}

func (self *logBook) read(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, self.record())
}

func (self *logBook) update(writer http.ResponseWriter, request *http.Request) {
	var body config.LogFile
	if !readBody(writer, request, &body) {
		return
	} else if err := self.apply(body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("failed to set log file: %v", err)})
	} else {
		writeJSON(writer, http.StatusOK, self.record())
	}
}

func (self *logBook) write(writer http.ResponseWriter, request *http.Request) {
	var body logLine
	if readBody(writer, request, &body) {
		self.line(body.Level, WindowSource, strings.TrimSpace(body.Text))
		writer.WriteHeader(http.StatusNoContent)
	}
}
