package server

import (
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

type Message struct {
	ID      uint64 `json:"id"`
	Time    int64  `json:"time"`
	Target  string `json:"target"`
	Level   string `json:"level"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	HTML    bool   `json:"html"`
	Details string `json:"details"`
}

type messageQueue struct {
	mutex    sync.Mutex
	changed  chan struct{}
	last     uint64
	messages []Message
}

const (
	TargetConsole = "console"
	TargetPopup   = "popup"
	LevelInfo     = "info"
	LevelWarning  = "warning"
	LevelError    = "error"
	MessageLimit  = 256
	MessageWait   = 25 * time.Second
)

// NOTE: Post also writes the message to the log file, a popup with its details.
func Post(message Message) uint64 {
	level, text := message.Level, message.Text
	if level == "" {
		level = LevelInfo
	}
	if message.Details != "" {
		text += "\n" + message.Details
	}
	hub.logs.line(level, message.Title, text)
	return hub.messages.post(message)
}

func (self *messageQueue) post(message Message) uint64 {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.last++
	message.ID, message.Time = self.last, time.Now().UnixMilli()
	if message.Target == "" {
		message.Target = TargetConsole
	}
	if message.Level == "" {
		message.Level = LevelInfo
	}
	self.messages = append(self.messages, message)
	if count := len(self.messages); count > MessageLimit {
		self.messages = slices.Delete(self.messages, 0, count-MessageLimit)
	}
	if self.changed != nil {
		close(self.changed)
		self.changed = nil
	}
	return message.ID
}

func (self *messageQueue) after(id uint64) ([]Message, chan struct{}) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := []Message{}
	for _, message := range self.messages {
		if message.ID > id {
			result = append(result, message)
		}
	}
	if self.changed == nil {
		self.changed = make(chan struct{})
	}
	return result, self.changed
}

func (self *messageQueue) acknowledge(id uint64) bool {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	count := len(self.messages)
	self.messages = slices.DeleteFunc(self.messages, func(message Message) bool {
		return message.ID == id && message.Target == TargetPopup
	})
	return len(self.messages) != count
}

func (self *messageQueue) list(writer http.ResponseWriter, request *http.Request) {
	id, err := strconv.ParseUint(request.URL.Query().Get("after"), 10, 64)
	if err != nil && request.URL.Query().Get("after") != "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	timer := time.NewTimer(MessageWait)
	defer timer.Stop()
	for {
		messages, changed := self.after(id)
		if len(messages) != 0 {
			writeJSON(writer, http.StatusOK, messages)
			return
		}
		select {
		case <-changed:
		case <-timer.C:
			writeJSON(writer, http.StatusOK, messages)
			return
		case <-request.Context().Done():
			return
		}
	}
}

func (self *messageQueue) confirm(writer http.ResponseWriter, request *http.Request) {
	if id, err := strconv.ParseUint(request.PathValue("id"), 10, 64); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if !self.acknowledge(id) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "message does not exist"})
	} else {
		writer.WriteHeader(http.StatusNoContent)
	}
}
