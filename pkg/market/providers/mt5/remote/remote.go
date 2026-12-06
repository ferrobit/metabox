package remote

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
)

type Config struct {
	Proxy    proxy.Config
	Listen   string
	Terminal string
	Timeout  time.Duration
	Ping     time.Duration
}

// NOTE: Health is what the pings tell of the expert: Answer is the time of its last pong, Busy how
// NOTE: long the expert was in its current event then (0: between events), Lost counts the pings
// NOTE: without a pong when the next one went, Problem is why the last event was refused (a
// NOTE: connector of another version), empty after an event is handled.
type Health struct {
	Sent      uint64
	Answered  uint64
	Lost      uint64
	RoundTrip time.Duration
	Busy      time.Duration
	Answer    time.Time
	Problem   string
}

// NOTE: Terminal is the address of the expert. An address without a port takes events from any
// NOTE: port of that host, an empty one from any host: the server answers the address the last
// NOTE: event came from, so an expert may use any free port of its own.
type Server struct {
	proxy    *proxy.Proxy
	conn     *net.UDPConn
	terminal netip.AddrPort
	host     netip.Addr
	learn    bool
	buffer   []byte
	timeout  time.Duration
	period   time.Duration
	ping     []byte
	sequence uint32
	sent     time.Time
	waiting  bool
	mutex    sync.Mutex
	health   Health
}

const (
	MaxDatagram = 65504
	PingPeriod  = time.Second
	PingWait    = time.Second
)

var _ proxy.Transport = &Server{}

func DefaultConfig() Config {
	return Config{Proxy: proxy.Config{Capacity: MaxDatagram, Records: 1024, Strings: 1024,
		Block: 64 << 10, Blocks: 4},
		Listen: "0.0.0.0:7400", Terminal: "127.0.0.1:7401", Timeout: 5 * time.Second,
		Ping: PingPeriod}
}

func Listen(config Config) (*Server, error) {
	if config.Proxy.Capacity > MaxDatagram {
		return nil, fmt.Errorf("capacity (%v) exceeds datagram size (%v)", config.Proxy.Capacity,
			MaxDatagram)
	} else if config.Timeout <= 0 {
		return nil, fmt.Errorf("invalid timeout (%v)", config.Timeout)
	} else if config.Ping < 0 {
		return nil, fmt.Errorf("invalid ping period (%v)", config.Ping)
	}
	result := &Server{buffer: make([]byte, MaxDatagram), timeout: config.Timeout,
		period: config.Ping, ping: make([]byte, proxy.PingSize)}
	if listen, err := netip.ParseAddrPort(config.Listen); err != nil {
		return nil, fmt.Errorf("failed to parse listen address '%v': %w", config.Listen, err)
	} else if err = result.parseTerminal(config.Terminal); err != nil {
		return nil, err
	} else if result.proxy, err = proxy.New(config.Proxy, result); err != nil {
		return nil, fmt.Errorf("failed to create proxy: %w", err)
	} else if result.conn, err = net.ListenUDP("udp", net.UDPAddrFromAddrPort(listen)); err != nil {
		return nil, fmt.Errorf("failed to listen on '%v': %w", config.Listen, err)
	}
	return result, nil
}

func (self *Server) Proxy() *proxy.Proxy {
	return self.proxy
}

// NOTE: Terminal is the address the expert sends from: the one of the last event when the server
// NOTE: learns it. It may be read only by the handler of the events.
func (self *Server) Terminal() netip.AddrPort {
	return self.terminal
}

func (self *Server) Address() netip.AddrPort {
	return self.conn.LocalAddr().(*net.UDPAddr).AddrPort()
}

func (self *Server) Close() error {
	return self.conn.Close()
}

func (self *Server) Health() Health {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.health
}

// NOTE: Serve pings the expert every period: while it waits for "done" of an event, or, when no
// NOTE: event came for a period, at once. The connector answers in a thread of its library
// NOTE: metabox_udp.dll at once, the time is the true round trip; an older connector answered only
// NOTE: in its own events and its timer.
func (self *Server) Serve() error {
	for {
		size, err := self.receive(self.pingTime(), true)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			err = self.sendPing()
		} else if err != nil && !errors.Is(err, net.ErrClosed) {
			return fmt.Errorf("failed to receive event: %w", err)
		} else if err == nil {
			err = self.handle(self.buffer[:size])
		}
		if errors.Is(err, net.ErrClosed) {
			return nil
		} else if err != nil {
			return err
		}
	}
}

func (self *Server) Receive() ([]byte, error) {
	if size, err := self.receive(time.Time{}, true); err != nil {
		return nil, fmt.Errorf("failed to receive event: %w", err)
	} else {
		return self.buffer[:size], nil
	}
}

func (self *Server) Reply(packet []byte) error {
	if _, err := self.conn.WriteToUDPAddrPort(packet, self.terminal); err != nil {
		return fmt.Errorf("failed to send done packet to '%v': %w", self.terminal, err)
	}
	return nil
}

func (self *Server) Exchange(packet []byte) ([]byte, error) {
	if _, err := self.conn.WriteToUDPAddrPort(packet, self.terminal); err != nil {
		return nil, fmt.Errorf("failed to send calls to '%v': %w", self.terminal, err)
	} else if size, err := self.receive(time.Now().Add(self.timeout), false); err != nil {
		return nil, fmt.Errorf("failed to receive results from '%v': %w", self.terminal, err)
	} else {
		return self.buffer[:size], nil
	}
}

func (self *Server) parseTerminal(text string) error {
	if text == "" {
		self.learn = true
	} else if host, err := netip.ParseAddr(text); err == nil {
		self.host, self.learn = host.Unmap(), true
	} else if self.terminal, err = netip.ParseAddrPort(text); err != nil {
		return fmt.Errorf("failed to parse terminal address '%v': %w", text, err)
	} else {
		self.terminal = netip.AddrPortFrom(self.terminal.Addr().Unmap(), self.terminal.Port())
	}
	return nil
}

func (self *Server) receive(deadline time.Time, event bool) (int, error) {
	if err := self.conn.SetReadDeadline(deadline); err != nil {
		return 0, fmt.Errorf("failed to set read deadline: %w", err)
	}
	for {
		size, source, err := self.conn.ReadFromUDPAddrPort(self.buffer)
		if err != nil {
			return 0, fmt.Errorf("failed to read datagram: %w", err)
		}
		source = netip.AddrPortFrom(source.Addr().Unmap(), source.Port())
		if source == self.terminal && self.answer(self.buffer[:size]) {
			continue
		} else if source == self.terminal {
			return size, nil
		} else if event && self.learn && (!self.host.IsValid() || source.Addr() == self.host) {
			self.terminal = source
			return size, nil
		}
	}
}

func (self *Server) handle(event []byte) error {
	output, err := self.proxy.Handle(event)
	if output == nil {
		self.setProblem(err)
		return nil
	}
	self.setProblem(nil)
	if err = self.pingEvent(); err != nil {
		return err
	} else if _, err = self.conn.WriteToUDPAddrPort(output, self.terminal); err != nil {
		return fmt.Errorf("failed to send done packet to '%v': %w", self.terminal, err)
	}
	return nil
}

func (self *Server) pingTime() time.Time {
	if self.period == 0 || !self.terminal.IsValid() {
		return time.Time{}
	}
	return self.sent.Add(self.period)
}

func (self *Server) sendPing() error {
	now := time.Now()
	self.sequence++
	self.mutex.Lock()
	if self.health.Sent++; self.waiting {
		self.health.Lost++
	}
	self.mutex.Unlock()
	self.sent, self.waiting = now, true
	packet := proxy.MakePing(self.ping, proxy.KindPing, self.sequence)
	if _, err := self.conn.WriteToUDPAddrPort(packet, self.terminal); errors.Is(err,
		net.ErrClosed) {
		return fmt.Errorf("failed to send ping to '%v': %w", self.terminal, err)
	}
	return nil
}

// NOTE: pingEvent pings the expert while it waits for the end of its event, when a ping is due.
// NOTE: An error is only a closed socket: a ping without a pong is counted as lost.
func (self *Server) pingEvent() error {
	if deadline := self.pingTime(); deadline.IsZero() || time.Now().Before(deadline) {
		return nil
	} else if err := self.sendPing(); err != nil {
		return err
	} else if err = self.conn.SetReadDeadline(time.Now().Add(PingWait)); err != nil {
		return fmt.Errorf("failed to set read deadline: %w", err)
	}
	for self.waiting {
		size, source, err := self.conn.ReadFromUDPAddrPort(self.buffer)
		if errors.Is(err, net.ErrClosed) {
			return fmt.Errorf("failed to read pong: %w", err)
		} else if err != nil {
			return nil
		} else if netip.AddrPortFrom(source.Addr().Unmap(), source.Port()) == self.terminal {
			self.answer(self.buffer[:size])
		}
	}
	return nil
}

func (self *Server) answer(packet []byte) bool {
	kind, sequence, ok := proxy.ReadPing(packet)
	if !ok || kind != proxy.KindPong {
		return false
	} else if self.waiting && sequence == self.sequence {
		now := time.Now()
		self.waiting = false
		self.mutex.Lock()
		defer self.mutex.Unlock()
		self.health.Answered++
		self.health.RoundTrip, self.health.Answer = now.Sub(self.sent), now
		self.health.Busy = proxy.ReadBusy(packet)
	}
	return true
}

func (self *Server) setProblem(err error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.health.Problem = ""; err != nil {
		self.health.Problem = err.Error()
	}
}
