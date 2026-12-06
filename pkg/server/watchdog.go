package server

import (
	"net/http"
	"sync/atomic"
	"time"
)

type pingWatchdog struct {
	last atomic.Int64
}

const (
	PingStartTimeout = time.Minute
	PingIdleTimeout  = 5 * time.Second
	PingCheckPeriod  = 250 * time.Millisecond
)

var hub struct {
	watchdog pingWatchdog
	messages messageQueue
	logs     logBook
}

func WaitIdle(startTimeout, idleTimeout time.Duration) {
	hub.watchdog.wait(startTimeout, idleTimeout)
}

func (self *pingWatchdog) ping(writer http.ResponseWriter, request *http.Request) {
	self.last.Store(time.Now().UnixNano())
	writer.WriteHeader(http.StatusNoContent)
}

func (self *pingWatchdog) wait(startTimeout, idleTimeout time.Duration) {
	started := time.Now()
	ticker := time.NewTicker(PingCheckPeriod)
	defer ticker.Stop()
	for range ticker.C {
		if last := self.last.Load(); last == 0 {
			if time.Since(started) > startTimeout {
				return
			}
		} else if time.Since(time.Unix(0, last)) > idleTimeout {
			return
		}
	}
}
