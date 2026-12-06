package terminal

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"time"

	"orion.io/tools/metabox/pkg/market/providers/mt5/direct"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
)

type DirectLink struct {
	direct *direct.Direct
	input  []byte
	output []byte
	err    error
	done   chan struct{}
}

// NOTE: LoopbackLink runs the expert in the same process: an event goes straight to its proxy.
type LoopbackLink struct {
	proxy  *proxy.Proxy
	buffer []byte
}

type RemoteLink struct {
	conn    *net.UDPConn
	server  netip.AddrPort
	buffer  []byte
	timeout time.Duration
	busy    time.Duration
}

const (
	MaxDatagram = 65504
	PollWait    = time.Millisecond
)

var (
	_ proxy.Transport = &DirectLink{}
	_ proxy.Transport = &LoopbackLink{}
	_ proxy.Transport = &RemoteLink{}
)

func NewDirectLink(target *direct.Direct) (*DirectLink, error) {
	if target == nil {
		return nil, errors.New("unexpected <nil> direct entry point")
	}
	return &DirectLink{direct: target, done: make(chan struct{})}, nil
}

func NewLoopbackLink(target *proxy.Proxy) (*LoopbackLink, error) {
	if target == nil {
		return nil, errors.New("unexpected <nil> proxy")
	}
	return &LoopbackLink{proxy: target}, nil
}

func DialRemote(local, server string, timeout time.Duration) (*RemoteLink, error) {
	result := &RemoteLink{buffer: make([]byte, MaxDatagram), timeout: timeout}
	if address, err := netip.ParseAddrPort(local); err != nil {
		return nil, fmt.Errorf("failed to parse local address '%v': %w", local, err)
	} else if result.server, err = netip.ParseAddrPort(server); err != nil {
		return nil, fmt.Errorf("failed to parse server address '%v': %w", server, err)
	} else if result.conn, err = net.ListenUDP("udp", net.UDPAddrFromAddrPort(address)); err != nil {
		return nil, fmt.Errorf("failed to listen on '%v': %w", local, err)
	}
	result.server = netip.AddrPortFrom(result.server.Addr().Unmap(), result.server.Port())
	return result, nil
}

func (self *DirectLink) Exchange(packet []byte) ([]byte, error) {
	self.input = packet
	go self.enter()
	<-self.done
	return self.output, self.err
}

func (self *DirectLink) enter() {
	self.output, self.err = self.direct.Entry(self.input)
	self.done <- struct{}{}
}

func (self *LoopbackLink) Exchange(packet []byte) ([]byte, error) {
	self.buffer = append(self.buffer[:0], packet...)
	return self.proxy.Handle(self.buffer)
}

func (self *RemoteLink) Address() netip.AddrPort {
	return self.conn.LocalAddr().(*net.UDPAddr).AddrPort()
}

// NOTE: SetBusy sets the time in the current event that the pongs of the link tell, as the
// NOTE: connector does.
func (self *RemoteLink) SetBusy(busy time.Duration) {
	self.busy = busy
}

func (self *RemoteLink) SetServer(server netip.AddrPort) {
	self.server = netip.AddrPortFrom(server.Addr().Unmap(), server.Port())
}

func (self *RemoteLink) Close() error {
	return self.conn.Close()
}

func (self *RemoteLink) Exchange(packet []byte) ([]byte, error) {
	if _, err := self.conn.WriteToUDPAddrPort(packet, self.server); err != nil {
		return nil, fmt.Errorf("failed to send packet to '%v': %w", self.server, err)
	} else if err = self.conn.SetReadDeadline(time.Now().Add(self.timeout)); err != nil {
		return nil, fmt.Errorf("failed to set read deadline: %w", err)
	}
	for {
		if size, source, err := self.conn.ReadFromUDPAddrPort(self.buffer); err != nil {
			return nil, fmt.Errorf("failed to receive packet from '%v': %w", self.server, err)
		} else if netip.AddrPortFrom(source.Addr().Unmap(), source.Port()) != self.server {
			continue
		} else if ping, err := self.answer(self.buffer[:size]); err != nil {
			return nil, err
		} else if !ping {
			return self.buffer[:size], nil
		}
	}
}

// NOTE: Poll answers the pings that came while the link waited for its next event, as the
// NOTE: connector does in its timer, and drops the rest. A read with a deadline in the past reads
// NOTE: nothing, so the deadline is PollWait ahead.
func (self *RemoteLink) Poll() error {
	if err := self.conn.SetReadDeadline(time.Now().Add(PollWait)); err != nil {
		return fmt.Errorf("failed to set read deadline: %w", err)
	}
	for {
		if size, source, err := self.conn.ReadFromUDPAddrPort(self.buffer); errors.Is(err,
			os.ErrDeadlineExceeded) {
			return nil
		} else if err != nil {
			return fmt.Errorf("failed to poll packets from '%v': %w", self.server, err)
		} else if netip.AddrPortFrom(source.Addr().Unmap(), source.Port()) != self.server {
			continue
		} else if _, err = self.answer(self.buffer[:size]); err != nil {
			return err
		}
	}
}

func (self *RemoteLink) answer(packet []byte) (bool, error) {
	if kind, _, ok := proxy.ReadPing(packet); !ok || kind != proxy.KindPing {
		return false, nil
	}
	proxy.SetKind(packet, proxy.KindPong)
	proxy.SetBusy(packet, self.busy)
	if _, err := self.conn.WriteToUDPAddrPort(packet, self.server); err != nil {
		return true, fmt.Errorf("failed to send pong to '%v': %w", self.server, err)
	}
	return true, nil
}
