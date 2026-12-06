package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
)

type options struct {
	library  string
	expert   string
	compiler string
	wine     string
	work     string
	silence  time.Duration
	idle     time.Duration
	period   time.Duration
}

type ping struct {
	sent   time.Time
	trip   time.Duration
	busy   time.Duration
	answer bool
}

type stand struct {
	options  options
	conn     *net.UDPConn
	expert   netip.AddrPort
	mutex    sync.Mutex
	pings    map[uint32]*ping
	sequence uint32
	steps    map[string]time.Time
	lines    []string
	answered int
	lost     int
	failures int
}

const (
	SlowAnswer  = 1500 * time.Millisecond
	LateAnswer  = 600 * time.Millisecond
	Margin      = 300 * time.Millisecond
	MaxMedian   = 10 * time.Millisecond
	MaxIdleBusy = 10 * time.Millisecond
	MinAnswered = 0.9
)

func main() {
	var config options
	flag.StringVar(&config.library, "dll", "pkg/ports/mql5/experts/metabox/metabox_udp.dll",
		"metabox_udp.dll to check")
	flag.StringVar(&config.expert, "expert", "scripts/stands/udpcheck/expert/expert.c",
		"source of the expert of the stand")
	flag.StringVar(&config.compiler, "cc", "x86_64-w64-mingw32-gcc", "C compiler for Windows")
	flag.StringVar(&config.wine, "wine", "wine", "Wine")
	flag.StringVar(&config.work, "work", filepath.Join(os.TempDir(), "metabox-udpcheck"),
		"work folder")
	flag.DurationVar(&config.silence, "silence", time.Second, "silence of the link")
	flag.DurationVar(&config.idle, "idle", 3*time.Second, "time the expert idles")
	flag.DurationVar(&config.period, "period", 50*time.Millisecond, "period of the pings")
	flag.Parse()
	result := &stand{options: config, pings: make(map[uint32]*ping),
		steps: make(map[string]time.Time)}
	if err := result.run(); err != nil {
		fmt.Printf("FAIL the stand could not run: %v\n", err)
		os.Exit(2)
	} else if result.failures != 0 {
		os.Exit(1)
	}
}

func (self *stand) run() error {
	start := time.Now()
	expert, err := self.prepare()
	if err != nil {
		return err
	}
	fmt.Printf("time to build the expert %v\n", time.Since(start).Round(time.Millisecond))
	listen := netip.MustParseAddrPort("127.0.0.1:0")
	if self.conn, err = net.ListenUDP("udp", net.UDPAddrFromAddrPort(listen)); err != nil {
		return fmt.Errorf("failed to listen on '%v': %w", listen, err)
	}
	defer self.conn.Close()
	port := self.conn.LocalAddr().(*net.UDPAddr).Port
	command := exec.Command(self.options.wine, expert, strconv.Itoa(port),
		strconv.Itoa(proxy.Magic), strconv.Itoa(proxy.PingSize), strconv.Itoa(int(proxy.KindPing)),
		strconv.Itoa(int(proxy.KindPong)), strconv.Itoa(int(self.options.silence.Milliseconds())),
		strconv.Itoa(int(self.options.idle.Milliseconds())))
	command.Dir, command.Env = self.options.work, append(os.Environ(), "WINEDEBUG=-all")
	output, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get output of '%v': %w", expert, err)
	} else if err = command.Start(); err != nil {
		return fmt.Errorf("failed to start '%v': %w", expert, err)
	}
	stop := make(chan struct{})
	go self.receive()
	go self.ping(stop)
	self.read(output)
	err = command.Wait()
	close(stop)
	if err != nil {
		self.report(false, "the expert ended: %v (%v)", err, strings.Join(self.lines, "; "))
	}
	self.check()
	fmt.Printf("time %v\n", time.Since(start).Round(time.Millisecond))
	return nil
}

// NOTE: prepare builds the expert into the work folder and puts the library next to it, where the
// NOTE: terminal finds it too: in the folder of the program that imports it.
func (self *stand) prepare() (string, error) {
	expert := filepath.Join(self.options.work, "expert.exe")
	if data, err := os.ReadFile(self.options.library); err != nil {
		return "", fmt.Errorf("failed to read library '%v': %w", self.options.library, err)
	} else if err = os.MkdirAll(self.options.work, 0o755); err != nil {
		return "", fmt.Errorf("failed to create work folder '%v': %w", self.options.work, err)
	} else if err = os.WriteFile(filepath.Join(self.options.work, "metabox_udp.dll"), data,
		0o644); err != nil {
		return "", fmt.Errorf("failed to copy library to '%v': %w", self.options.work, err)
	} else if output, err := exec.Command(self.options.compiler, "-std=c11", "-O2", "-o", expert,
		self.options.expert).CombinedOutput(); err != nil {
		return "", fmt.Errorf("failed to compile '%v': %w: %s", self.options.expert, err, output)
	}
	return expert, nil
}

func (self *stand) read(output io.Reader) {
	scanner := bufio.NewScanner(output)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)
		self.mutex.Lock()
		if self.lines = append(self.lines, line); len(fields) >= 2 && fields[0] == "step" {
			self.steps[strings.Join(fields[1:], " ")] = time.Now()
		} else if len(fields) == 2 && fields[0] == "answered" {
			self.answered, _ = strconv.Atoi(fields[1])
		}
		self.mutex.Unlock()
	}
}

func (self *stand) receive() {
	buffer := make([]byte, 65536)
	for {
		size, source, err := self.conn.ReadFromUDPAddrPort(buffer)
		if err != nil {
			return
		}
		now := time.Now()
		if kind, sequence, ok := proxy.ReadPing(buffer[:size]); ok && kind == proxy.KindPong {
			self.mutex.Lock()
			if item, found := self.pings[sequence]; found && !item.answer {
				item.trip, item.busy, item.answer = now.Sub(item.sent), proxy.ReadBusy(buffer[:size]),
					true
			}
			self.mutex.Unlock()
			continue
		}
		self.mutex.Lock()
		self.expert = source
		self.mutex.Unlock()
		switch string(buffer[:size]) {
		case "hello":
			self.send([]byte("world"), source)
		case "slow":
			time.AfterFunc(SlowAnswer, func() {
				self.send([]byte("slow done"), source)
			})
		case "late":
			time.AfterFunc(LateAnswer, func() {
				self.send([]byte("late done"), source)
			})
		}
	}
}

func (self *stand) send(data []byte, target netip.AddrPort) {
	if _, err := self.conn.WriteToUDPAddrPort(data, target); err != nil {
		self.mutex.Lock()
		self.lost++
		self.mutex.Unlock()
	}
}

func (self *stand) ping(stop chan struct{}) {
	ticker := time.NewTicker(self.options.period)
	defer ticker.Stop()
	buffer := make([]byte, proxy.PingSize)
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		self.mutex.Lock()
		target := self.expert
		if target.IsValid() {
			self.sequence++
			self.pings[self.sequence] = &ping{sent: time.Now()}
		}
		sequence := self.sequence
		self.mutex.Unlock()
		if target.IsValid() {
			self.send(proxy.MakePing(buffer, proxy.KindPing, sequence), target)
		}
	}
}

func (self *stand) window(from, to time.Time) (int, []time.Duration) {
	var trips []time.Duration
	count := 0
	for _, item := range self.pings {
		if item.sent.Before(from) || !item.sent.Before(to) {
			continue
		} else if count++; item.answer {
			trips = append(trips, item.trip)
		}
	}
	slices.Sort(trips)
	return count, trips
}

// NOTE: busy gives the shortest and the longest time in an event that the pongs of a window told.
func (self *stand) busy(from, to time.Time) (time.Duration, time.Duration) {
	shortest, longest := time.Duration(-1), time.Duration(-1)
	for _, item := range self.pings {
		if item.sent.Before(from) || !item.sent.Before(to) || !item.answer {
			continue
		} else if shortest < 0 || item.busy < shortest {
			shortest = item.busy
		}
		longest = max(longest, item.busy)
	}
	return shortest, longest
}

func (self *stand) check() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, step := range []string{"exchange ok", "busy ok", "late ok"} {
		_, found := self.steps[step]
		self.report(found, "step %v", step)
	}
	idle, busy, silent := self.steps["idle"], self.steps["busy"], self.steps["silent"]
	late, closed, end := self.steps["late"], self.steps["closed"], self.steps["end"]
	if idle.IsZero() || busy.IsZero() || silent.IsZero() || late.IsZero() || closed.IsZero() ||
		end.IsZero() {
		self.report(false, "the expert did not run every step: %v", strings.Join(self.lines, "; "))
		return
	}
	if count, trips := self.window(idle.Add(Margin), busy); len(trips) == 0 {
		self.report(false, "idle expert: no pong of %v pings", count)
	} else {
		median, longest := trips[len(trips)/2], trips[len(trips)-1]
		self.report(float64(len(trips)) >= MinAnswered*float64(count) && median <= MaxMedian,
			"idle expert: %v of %v pings answered, round trip median %v, max %v", len(trips),
			count, median.Round(time.Microsecond), longest.Round(time.Microsecond))
		_, most := self.busy(idle.Add(Margin), busy)
		self.report(most >= 0 && most <= MaxIdleBusy,
			"idle expert: its pongs tell at most %v in an event, %v expected at most", most,
			MaxIdleBusy)
	}
	from, to := busy.Add(self.options.silence+Margin/3), busy.Add(SlowAnswer-Margin/3)
	if count, trips := self.window(from, to); count == 0 {
		self.report(false, "expert in an exchange longer than its silence: no pings")
	} else {
		self.report(float64(len(trips)) >= MinAnswered*float64(count),
			"expert in an exchange longer than its silence: %v of %v pings answered", len(trips),
			count)
		least, most := self.busy(from, to)
		low, high := from.Sub(busy)-Margin/3, to.Sub(busy)+Margin/3
		self.report(least >= low && most <= high,
			"expert in an event: its pongs tell %v to %v in the event, %v to %v expected", least,
			most, low, high)
	}
	if count, trips := self.window(silent.Add(self.options.silence+Margin), late); count == 0 {
		self.report(false, "silent expert: no pings")
	} else {
		self.report(len(trips) == 0, "silent expert: %v of %v pings answered, none expected",
			len(trips), count)
	}
	if count, trips := self.window(closed.Add(Margin/3), end); count == 0 {
		self.report(false, "closed link: no pings")
	} else {
		self.report(len(trips) == 0, "closed link: %v of %v pings answered, none expected",
			len(trips), count)
	}
	self.report(self.answered > 0 && self.lost == 0,
		"the library counted %v pongs, %v datagrams of the stand not sent", self.answered,
		self.lost)
}

func (self *stand) report(ok bool, format string, arguments ...any) {
	if ok {
		fmt.Printf("ok   "+format+"\n", arguments...)
	} else {
		self.failures++
		fmt.Printf("FAIL "+format+"\n", arguments...)
	}
}
