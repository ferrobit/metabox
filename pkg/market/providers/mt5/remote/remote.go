package remote

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
)

type Config struct {
	Proxy    proxy.Config
	Listen   string
	Terminal string
	Timeout  time.Duration
}

type Server struct {
	proxy    *proxy.Proxy
	conn     *net.UDPConn
	terminal netip.AddrPort
	buffer   []byte
	timeout  time.Duration
}

const MaxDatagram = 65504

var _ proxy.Transport = &Server{}

func DefaultConfig() Config {
	return Config{Proxy: proxy.Config{Capacity: MaxDatagram, Records: 1024, Strings: 1024,
		Block: 64 << 10, Blocks: 4},
		Listen: "0.0.0.0:7400", Terminal: "127.0.0.1:7401", Timeout: 5 * time.Second}
}

func Listen(config Config) (*Server, error) {
	if config.Proxy.Capacity > MaxDatagram {
		return nil, fmt.Errorf("capacity (%v) exceeds datagram size (%v)", config.Proxy.Capacity,
			MaxDatagram)
	} else if config.Timeout <= 0 {
		return nil, fmt.Errorf("invalid timeout (%v)", config.Timeout)
	}
	result := &Server{buffer: make([]byte, MaxDatagram), timeout: config.Timeout}
	if listen, err := netip.ParseAddrPort(config.Listen); err != nil {
		return nil, fmt.Errorf("failed to parse listen address '%v': %w", config.Listen, err)
	} else if result.terminal, err = netip.ParseAddrPort(config.Terminal); err != nil {
		return nil, fmt.Errorf("failed to parse terminal address '%v': %w", config.Terminal, err)
	} else if result.proxy, err = proxy.New(config.Proxy, result); err != nil {
		return nil, fmt.Errorf("failed to create proxy: %w", err)
	} else if result.conn, err = net.ListenUDP("udp", net.UDPAddrFromAddrPort(listen)); err != nil {
		return nil, fmt.Errorf("failed to listen on '%v': %w", config.Listen, err)
	}
	result.terminal = netip.AddrPortFrom(result.terminal.Addr().Unmap(), result.terminal.Port())
	return result, nil
}

func (self *Server) Proxy() *proxy.Proxy {
	return self.proxy
}

func (self *Server) Address() netip.AddrPort {
	return self.conn.LocalAddr().(*net.UDPAddr).AddrPort()
}

func (self *Server) Close() error {
	return self.conn.Close()
}

func (self *Server) Serve() error {
	for {
		if size, err := self.receive(time.Time{}); errors.Is(err, net.ErrClosed) {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to receive event: %w", err)
		} else if output, _ := self.proxy.Handle(self.buffer[:size]); output == nil {
			continue
		} else if _, err = self.conn.WriteToUDPAddrPort(output, self.terminal); err != nil {
			return fmt.Errorf("failed to send done packet to '%v': %w", self.terminal, err)
		}
	}
}

func (self *Server) Receive() ([]byte, error) {
	if size, err := self.receive(time.Time{}); err != nil {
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
	} else if size, err := self.receive(time.Now().Add(self.timeout)); err != nil {
		return nil, fmt.Errorf("failed to receive results from '%v': %w", self.terminal, err)
	} else {
		return self.buffer[:size], nil
	}
}

func (self *Server) receive(deadline time.Time) (int, error) {
	if err := self.conn.SetReadDeadline(deadline); err != nil {
		return 0, fmt.Errorf("failed to set read deadline: %w", err)
	}
	for {
		if size, source, err := self.conn.ReadFromUDPAddrPort(self.buffer); err != nil {
			return 0, fmt.Errorf("failed to read datagram: %w", err)
		} else if netip.AddrPortFrom(source.Addr().Unmap(), source.Port()) == self.terminal {
			return size, nil
		}
	}
}
