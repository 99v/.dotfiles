package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const ledPath = "/proc/acpi/ibm/led"

var (
	lastState string
	mu        sync.Mutex
)

func findSwaySocket() string {
	uid := os.Getuid()
	pattern := filepath.Join("/run/user", strconv.Itoa(uid), "sway-ipc.*.sock")
	for {
		matches, _ := filepath.Glob(pattern)
		sort.Slice(matches, func(i, j int) bool {
			fi, ei := os.Stat(matches[i])
			fj, ej := os.Stat(matches[j])
			if ei != nil || ej != nil {
				return false
			}
			return fi.ModTime().After(fj.ModTime())
		})
		for _, s := range matches {
			if _, err := os.Stat(s); err == nil {
				return s
			}
		}
		time.Sleep(time.Second)
	}
}

func setLed(state string, force bool) {
	mu.Lock()
	defer mu.Unlock()
	if !force && state == lastState {
		return
	}
	if err := os.WriteFile(ledPath, []byte(state+"\n"), 0664); err == nil {
		lastState = state
	}
}

func swayRequest(conn net.Conn, msgType uint32, payload []byte) ([]byte, error) {
	hdr := make([]byte, 14)
	copy(hdr[:6], "i3-ipc")
	binary.LittleEndian.PutUint32(hdr[6:10], uint32(len(payload)))
	binary.LittleEndian.PutUint32(hdr[10:14], msgType)
	if _, err := conn.Write(append(hdr, payload...)); err != nil {
		return nil, err
	}
	respHdr := make([]byte, 14)
	if _, err := conn.Read(respHdr); err != nil {
		return nil, err
	}
	sz := binary.LittleEndian.Uint32(respHdr[6:10])
	body := make([]byte, sz)
	var readTot uint32
	for readTot < sz {
		n, err := conn.Read(body[readTot:])
		if err != nil {
			return nil, err
		}
		readTot += uint32(n)
	}
	return body, nil
}

func getLayoutIndex(sock string) int {
	conn, err := net.DialTimeout("unix", sock, time.Second)
	if err != nil {
		return 0
	}
	defer conn.Close()
	body, err := swayRequest(conn, 100, nil) // GET_INPUTS
	if err != nil {
		return 0
	}
	var inputs []struct {
		Type   string `json:"type"`
		Name   string `json:"name"`
		Index  int    `json:"xkb_active_layout_index"`
		Layout string `json:"xkb_active_layout_name"`
	}
	if json.Unmarshal(body, &inputs) != nil {
		return 0
	}
	for _, in := range inputs {
		if in.Type == "keyboard" && !strings.Contains(strings.ToLower(in.Name), "hda intel") {
			if strings.Contains(strings.ToLower(in.Layout), "russian") || in.Index == 1 {
				return 1
			}
			return 0
		}
	}
	return 0
}

func setSwayLayout(sock string, idx int) {
	conn, err := net.DialTimeout("unix", sock, time.Second)
	if err != nil {
		return
	}
	defer conn.Close()
	cmd := "input type:keyboard xkb_switch_layout " + strconv.Itoa(idx)
	_, _ = swayRequest(conn, 0, []byte(cmd)) // RUN_COMMAND
}

func syncLayout(sock string, force bool) int {
	idx := getLayoutIndex(sock)
	if idx == 1 {
		setLed("0 on", force)
	} else {
		setLed("0 off", force)
	}
	return idx
}

func syncAudioLeds() {
	check := func(target, sysfs string) {
		out, err := exec.Command("wpctl", "get-volume", target).Output()
		if err != nil {
			return
		}
		val := "0"
		if strings.Contains(string(out), "[MUTED]") {
			val = "1"
		}
		_ = os.WriteFile(sysfs, []byte(val), 0664)
	}
	check("@DEFAULT_AUDIO_SINK@", "/sys/class/leds/platform::mute/brightness")
	check("@DEFAULT_AUDIO_SOURCE@", "/sys/class/leds/platform::micmute/brightness")
}

func audioLedLoop() {
	syncAudioLeds()
	for {
		cmd := exec.Command("pactl", "subscribe")
		stdout, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			line := sc.Text()
			if strings.Contains(line, "on sink") || strings.Contains(line, "on source") || strings.Contains(line, "on server") {
				syncAudioLeds()
			}
		}
		_ = cmd.Wait()
		time.Sleep(time.Second)
	}
}

func batteryLoop(sock string) {
	for {
		time.Sleep(15 * time.Second)
		bats, _ := filepath.Glob("/sys/class/power_supply/BAT*")
		lowBat := false
		for _, b := range bats {
			capB, err1 := os.ReadFile(filepath.Join(b, "capacity"))
			stB, err2 := os.ReadFile(filepath.Join(b, "status"))
			if err1 != nil || err2 != nil {
				continue
			}
			capVal, _ := strconv.Atoi(strings.TrimSpace(string(capB)))
			if strings.TrimSpace(string(stB)) == "Discharging" && capVal < 15 {
				lowBat = true
			}
		}
		if lowBat {
			setLed("0 blink", true)
			time.Sleep(1500 * time.Millisecond)
			syncLayout(sock, true)
		}
	}
}

func main() {
	sock := findSwaySocket()
	syncLayout(sock, true)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGUSR1)
	go func() {
		for range sigCh {
			syncLayout(sock, true)
			syncAudioLeds()
		}
	}()

	go func() {
		for {
			cmd := exec.Command("dbus-monitor", "--system", "type='signal',interface='org.freedesktop.login1.Manager',member='PrepareForSleep'")
			stdout, err := cmd.StdoutPipe()
			if err != nil || cmd.Start() != nil {
				time.Sleep(3 * time.Second)
				continue
			}
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				if strings.Contains(sc.Text(), "boolean false") {
					for _, d := range []time.Duration{200 * time.Millisecond, 1200 * time.Millisecond, 2500 * time.Millisecond} {
						time.Sleep(d)
						sock = findSwaySocket()
						syncLayout(sock, true)
						syncAudioLeds()
					}
				}
			}
			_ = cmd.Wait()
			time.Sleep(time.Second)
		}
	}()

	go batteryLoop(sock)
	go audioLedLoop()

	winLayouts := map[int64]int{}
	var focusedID int64

	for {
		conn, err := net.Dial("unix", sock)
		if err != nil {
			time.Sleep(time.Second)
			sock = findSwaySocket()
			continue
		}
		_, _ = swayRequest(conn, 2, []byte(`["input","window","workspace"]`))
		for {
			hdr := make([]byte, 14)
			if _, err := conn.Read(hdr); err != nil {
				break
			}
			sz := binary.LittleEndian.Uint32(hdr[6:10])
			evType := binary.LittleEndian.Uint32(hdr[10:14])
			body := make([]byte, sz)
			var readTot uint32
			for readTot < sz {
				n, err := conn.Read(body[readTot:])
				if err != nil {
					break
				}
				readTot += uint32(n)
			}
			if evType == 0x80000015 && strings.Contains(string(body), "xkb_layout") {
				idx := syncLayout(sock, false)
				if focusedID != 0 {
					winLayouts[focusedID] = idx
				}
			} else if evType == 0x80000003 { // WINDOW event
				var ev struct {
					Change    string `json:"change"`
					Container struct {
						ID int64 `json:"id"`
					} `json:"container"`
				}
				if json.Unmarshal(body, &ev) == nil && ev.Container.ID != 0 {
					if ev.Change == "close" {
						delete(winLayouts, ev.Container.ID)
					} else if ev.Change == "focus" {
						focusedID = ev.Container.ID
						target := winLayouts[focusedID]
						if getLayoutIndex(sock) != target {
							setSwayLayout(sock, target)
						}
					}
				}
			} else if evType == 0x80000000 { // WORKSPACE event
				var ev struct {
					Change  string `json:"change"`
					Current struct {
						Nodes         []json.RawMessage `json:"nodes"`
						FloatingNodes []json.RawMessage `json:"floating_nodes"`
					} `json:"current"`
				}
				if json.Unmarshal(body, &ev) == nil && ev.Change == "focus" {
					if len(ev.Current.Nodes) == 0 && len(ev.Current.FloatingNodes) == 0 {
						focusedID = 0
						if getLayoutIndex(sock) != 0 {
							setSwayLayout(sock, 0)
						}
					}
				}
			}
		}
		conn.Close()
		time.Sleep(500 * time.Millisecond)
	}
}
