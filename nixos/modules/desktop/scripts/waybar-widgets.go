package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"net"
	"fmt"
	"html"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Output struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
}

func emit(text, tooltip, cls string) {
	b, _ := json.Marshal(Output{Text: text, Tooltip: tooltip, Class: cls})
	fmt.Println(string(b))
}

func runCmd(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func readStr(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readInt64(path string) (int64, bool) {
	s := readStr(path)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}

func sep(width int) string {
	return `<span color="#414868">` + strings.Repeat("─", width) + `</span>`
}

func sepTitle(width int, title string) string {
	t := " " + title + " "
	r := []rune(t)
	center := 17
	dotIdx := -1
	for i, ch := range r {
		if ch == '·' {
			dotIdx = i
			break
		}
	}
	var l, right int
	if dotIdx != -1 {
		l = max(1, center-dotIdx)
		right = max(1, width-l-len(r))
	} else {
		rem := max(2, width-len(r))
		l = rem / 2
		right = rem - l
	}
	return fmt.Sprintf(`<span color="#414868">%s</span><span color="#c0caf5">%s</span><span color="#414868">%s</span>`,
		strings.Repeat("─", l), html.EscapeString(t), strings.Repeat("─", right))
}

func makeBar(pct, width int, col string) string {
	pct = max(0, min(100, pct))
	filled := max(0, min(width, int(math.Round(float64(pct*width)/100.0))))
	return fmt.Sprintf(`<span color="%s">%s</span><span color="#3b4261">%s</span>`,
		col, strings.Repeat("▰", filled), strings.Repeat("▱", width-filled))
}

func truncStr(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen-1]) + "…"
}

func readRaplWatts() (float64, bool) {
	if matches, _ := filepath.Glob("/sys/class/drm/card*/device/hwmon/hwmon*/power1_average"); len(matches) > 0 {
		if uw, ok := readInt64(matches[0]); ok && uw > 0 {
			return float64(uw) / 1e6, true
		}
	}
	for _, p := range []string{"/sys/class/powercap/intel-rapl:1/energy_uj", "/sys/class/powercap/intel-rapl:0/energy_uj"} {
		cur, ok := readInt64(p)
		if !ok {
			continue
		}
		now := time.Now().UnixNano()
		sf := "/tmp/waybar_rapl_prev.json"
		var prev struct {
			E int64 `json:"e"`
			T int64 `json:"t"`
		}
		if b, err := os.ReadFile(sf); err == nil {
			_ = json.Unmarshal(b, &prev)
		}
		b, _ := json.Marshal(struct {
			E int64 `json:"e"`
			T int64 `json:"t"`
		}{cur, now})
		_ = os.WriteFile(sf, b, 0644)
		if prev.T > 0 && now > prev.T && cur >= prev.E {
			dt := float64(now-prev.T) / 1e9
			return (float64(cur-prev.E) / 1e6) / dt, true
		}
		return 0, true
	}
	return 0, false
}

func readFan() string {
	fanRPM, fanLvl := "N/A", ""
	for _, line := range strings.Split(readStr("/proc/acpi/ibm/fan"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "speed:" {
			fanRPM = f[1] + " RPM"
		} else if len(f) >= 2 && f[0] == "level:" {
			fanLvl = f[1]
		}
	}
	if fanLvl != "" && fanRPM != "N/A" {
		return fmt.Sprintf("%s (L%s)", fanRPM, fanLvl)
	}
	return fanRPM
}

func cpuColor(pct int) string {
	if pct >= 75 {
		return "#f7768e"
	}
	if pct >= 40 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func fmtPct(p int) string {
	if p < 0 {
		p = 0
	}
	return fmt.Sprintf("%02d%%", p)
}

func runCPU() {
	type stat struct{ Idle, Total uint64 }
	cur := map[string]stat{}
	for _, line := range strings.Split(readStr("/proc/stat"), "\n") {
		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 8 {
			continue
		}
		var tot uint64
		var vals [7]uint64
		for i := 0; i < 7; i++ {
			vals[i], _ = strconv.ParseUint(f[i+1], 10, 64)
			tot += vals[i]
		}
		cur[f[0]] = stat{Idle: vals[3] + vals[4], Total: tot}
	}
	sf := "/tmp/waybar_cpu_prev_go.json"
	prev := map[string]stat{}
	if b, err := os.ReadFile(sf); err == nil {
		_ = json.Unmarshal(b, &prev)
	}
	if b, err := json.Marshal(cur); err == nil {
		_ = os.WriteFile(sf, b, 0644)
	}
	usages := map[string]int{}
	var cores []string
	for k, c := range cur {
		if p, ok := prev[k]; ok && c.Total > p.Total {
			dt, di := c.Total-p.Total, c.Idle-p.Idle
			usages[k] = int(math.Round(100.0 * float64(dt-di) / float64(dt)))
		}
		if k != "cpu" {
			cores = append(cores, k)
		}
	}
	sort.Slice(cores, func(i, j int) bool {
		a, _ := strconv.Atoi(cores[i][3:])
		b, _ := strconv.Atoi(cores[j][3:])
		return a < b
	})
	ncpu := max(1, len(cores))
	temp := "N/A"
	if f := strings.Fields(readStr("/proc/acpi/ibm/thermal")); len(f) >= 1 && f[0] != "-128" {
		temp = f[0] + "°C"
	}
	var fSum float64
	var fCnt int
	matches, _ := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq")
	for _, m := range matches {
		if v, ok := readInt64(m); ok {
			fSum += float64(v)
			fCnt++
		}
	}
	freq := ""
	if fCnt > 0 {
		freq = fmt.Sprintf("%.2fG", (fSum/float64(fCnt))/1e6)
	}
	load := ""
	if f := strings.Fields(readStr("/proc/loadavg")); len(f) >= 3 {
		load = fmt.Sprintf("Load %s %s %s", f[0], f[1], f[2])
	}
	tot := usages["cpu"]
	rows := []string{
		sepTitle(36, load),
		"",
		fmt.Sprintf(`<span color="#7dcfff">CPU</span> %s <span color="%s">%02d%%</span> <span color="#bb9af7">%s</span> <span color="#7aa2f7">%s</span>`,
			makeBar(tot, 14, cpuColor(tot)), cpuColor(tot), tot, temp, freq),
		sep(36),
	}
	half := (len(cores) + 1) / 2
	for i := 0; i < half; i++ {
		u1 := usages[cores[i]]
		l := fmt.Sprintf(`<span color="#a9b1d6">C%02d</span> %s <span color="%s">%02d%%</span>`, i, makeBar(u1, 8, cpuColor(u1)), cpuColor(u1), u1)
		if i+half < len(cores) {
			u2 := usages[cores[i+half]]
			r := fmt.Sprintf(`<span color="#a9b1d6">C%02d</span> %s <span color="%s">%02d%%</span>`, i+half, makeBar(u2, 8, cpuColor(u2)), cpuColor(u2), u2)
			rows = append(rows, l+` <span color="#414868">│</span> `+r)
		} else {
			rows = append(rows, l)
		}
	}
	rows = append(rows, "", sepTitle(36, "Fan "+readFan()), "", sepTitle(36, "Top CPU"))
	var topCPU []string
	var totDelta uint64
	if p, ok := prev["cpu"]; ok && cur["cpu"].Total > p.Total {
		totDelta = cur["cpu"].Total - p.Total
	}
	if tot >= 15 && totDelta > 0 {
		type cpuProc struct {
			pcpu float64
			comm string
		}
		pf := "/tmp/waybar_proc_prev.json"
		prevProcs := map[string]uint64{}
		if b, err := os.ReadFile(pf); err == nil {
			_ = json.Unmarshal(b, &prevProcs)
		}
		curProcs := map[string]uint64{}
		var cpuList []cpuProc
		procDirs, _ := filepath.Glob("/proc/[0-9]*/stat")
		for _, sp := range procDirs {
			raw := readStr(sp)
			lp, rp := strings.IndexByte(raw, '('), strings.LastIndexByte(raw, ')')
			if lp < 0 || rp <= lp+1 {
				continue
			}
			comm := raw[lp+1 : rp]
			if strings.Contains(comm, "waybar-wrap") || comm == "waybar-widgets" {
				continue
			}
			f := strings.Fields(raw[rp+2:])
			if len(f) < 13 {
				continue
			}
			utime, _ := strconv.ParseUint(f[11], 10, 64)
			stime, _ := strconv.ParseUint(f[12], 10, 64)
			pid := filepath.Base(filepath.Dir(sp))
			ticks := utime + stime
			curProcs[pid] = ticks
			if pt, ok := prevProcs[pid]; ok && ticks > pt {
				pcpu := 100.0 * float64(ticks-pt) * float64(ncpu) / float64(totDelta)
				if pcpu >= 0.5 {
					cpuList = append(cpuList, cpuProc{pcpu: pcpu, comm: comm})
				}
			}
		}
		if b, err := json.Marshal(curProcs); err == nil {
			_ = os.WriteFile(pf, b, 0644)
		}
		sort.Slice(cpuList, func(i, j int) bool { return cpuList[i].pcpu > cpuList[j].pcpu })
		gradCols := []string{"#f7768e", "#f98982", "#fb9c76", "#e0af68", "#c8be69", "#b3c669", "#9ece6a", "#86c97c"}
		for i := 0; i < len(cpuList) && len(topCPU) < 8; i++ {
			col := gradCols[min(i, len(gradCols)-1)]
			topCPU = append(topCPU, fmt.Sprintf(`<span color="%s">%4.1f%%</span> <span color="#cfc9c2">%-10s</span>`,
				col, cpuList[i].pcpu/float64(ncpu), html.EscapeString(truncStr(cpuList[i].comm, 10))))
		}
	}
	for len(topCPU) < 8 {
		lbl := "..."
		if len(topCPU) == 0 {
			lbl = "idle"
		}
		topCPU = append(topCPU, fmt.Sprintf(`<span color="#565f89">%-16s</span>`, lbl))
	}
	for i := 0; i < 4; i++ {
		rows = append(rows, topCPU[i]+` <span color="#414868">│</span> `+topCPU[i+4])
	}
	cls := "normal"
	if tot >= 85 {
		cls = "critical"
	} else if tot >= 60 {
		cls = "warning"
	}
	emit(fmt.Sprintf(" %02d", tot), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}
func fmtBytesShort(b uint64) string {
	gib := float64(b) / (1024 * 1024 * 1024)
	if gib >= 1.0 {
		return fmt.Sprintf("%.1fG", gib)
	}
	return fmt.Sprintf("%.0fM", float64(b)/(1024*1024))
}

func memColor(pct int) string {
	if pct >= 85 {
		return "#f7768e"
	}
	if pct >= 65 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func runMem() {
	info := map[string]uint64{}
	for _, line := range strings.Split(readStr("/proc/meminfo"), "\n") {
		p := strings.SplitN(line, ":", 2)
		if len(p) == 2 {
			if f := strings.Fields(p[1]); len(f) > 0 {
				v, _ := strconv.ParseUint(f[0], 10, 64)
				info[p[0]] = v * 1024
			}
		}
	}
	mTot := max(uint64(1), info["MemTotal"])
	mUsed := uint64(0)
	if mTot > info["MemAvailable"] {
		mUsed = mTot - info["MemAvailable"]
	}
	mPct := int(math.Round(float64(mUsed*100) / float64(mTot)))
	cached := info["Cached"] + info["Buffers"] + info["SReclaimable"]
	sTot := info["SwapTotal"]
	sUsed := uint64(0)
	if sTot > info["SwapFree"] {
		sUsed = sTot - info["SwapFree"]
	}
	sPct := 0
	if sTot > 0 {
		sPct = int(math.Round(float64(sUsed*100) / float64(sTot)))
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">%-4s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"RAM", makeBar(mPct, 12, memColor(mPct)), memColor(mPct), mPct, fmtBytesShort(mUsed), fmtBytesShort(mTot)),
	}
	if sTot > 0 {
		rows = append(rows, fmt.Sprintf(`<span color="#bb9af7">%-4s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"Swap", makeBar(sPct, 12, memColor(sPct)), memColor(sPct), sPct, fmtBytesShort(sUsed), fmtBytesShort(sTot)))
	}
	rows = append(rows,
		sep(34),
		func() string {
			center := func(txt string, w int) (int, int) {
				pad := max(0, w-len([]rune(txt)))
				return pad / 2, pad - pad/2
			}
			cStr, aStr := fmtBytesShort(cached), fmtBytesShort(info["MemAvailable"])
			l1, r1 := center("Cache "+cStr, 16)
			l2, r2 := center("Avail "+aStr, 16)
			return fmt.Sprintf(`%s<span color="#a9b1d6">Cache</span> <span color="#cfc9c2">%s</span>%s<span color="#414868">│</span>%s<span color="#a9b1d6">Avail</span> <span color="#cfc9c2">%s</span>%s`,
				strings.Repeat(" ", l1), cStr, strings.Repeat(" ", r1),
				strings.Repeat(" ", l2), aStr, strings.Repeat(" ", r2))
		}(),
	)
	rows = append(rows, "", sepTitle(34, "Top Memory (RSS)"))
	var topMem []string
	if mUsed >= 4*1024*1024*1024 {
		type memProc struct {
			rss  uint64
			comm string
		}
		var memList []memProc
		pageSz := uint64(os.Getpagesize())
		statmFiles, _ := filepath.Glob("/proc/[0-9]*/statm")
		for _, mp := range statmFiles {
			f := strings.Fields(readStr(mp))
			if len(f) < 2 {
				continue
			}
			pages, _ := strconv.ParseUint(f[1], 10, 64)
			if pages == 0 {
				continue
			}
			comm := readStr(filepath.Dir(mp) + "/comm")
			if comm == "" {
				continue
			}
			memList = append(memList, memProc{rss: pages * pageSz, comm: comm})
		}
		sort.Slice(memList, func(i, j int) bool { return memList[i].rss > memList[j].rss })
		gradCols := []string{"#f7768e", "#f98982", "#fb9c76", "#e0af68", "#c8be69", "#b3c669", "#9ece6a", "#86c97c"}
		for i := 0; i < len(memList) && len(topMem) < 8; i++ {
			col := gradCols[min(i, len(gradCols)-1)]
			topMem = append(topMem, fmt.Sprintf(`<span color="%s">%5s</span> <span color="#cfc9c2">%-9s</span>`,
				col, fmtBytesShort(memList[i].rss), html.EscapeString(truncStr(memList[i].comm, 9))))
		}
	}
	for len(topMem) < 8 {
		lbl := "..."
		if len(topMem) == 0 {
			lbl = "idle"
		}
		topMem = append(topMem, fmt.Sprintf(`<span color="#565f89">%-15s</span>`, lbl))
	}
	for i := 0; i < 4; i++ {
		rows = append(rows, topMem[i]+` <span color="#414868">│</span> `+topMem[i+4])
	}
	cls := "normal"
	if mPct >= 85 {
		cls = "critical"
	} else if mPct >= 70 {
		cls = "warning"
	}
	emit(fmt.Sprintf(" %02d", mPct), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}
func batColor(pct int, chg bool) string {
	if chg {
		return "#7dcfff"
	}
	if pct <= 15 {
		return "#f7768e"
	}
	if pct <= 35 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func runBat() {
	bats, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	sort.Strings(bats)
	if len(bats) == 0 {
		emit(" AC", "<tt><span color=\"#7dcfff\">AC Power</span></tt>", "normal")
		return
	}
	b := bats[0]
	cap64, _ := readInt64(b + "/capacity")
	cap := int(cap64)
	st := readStr(b + "/status")
	if st == "" {
		st = "Unknown"
	}
	pUW, hasP := readInt64(b + "/power_now")
	vUV, hasV := readInt64(b + "/voltage_now")
	cUA, hasC := readInt64(b + "/current_now")
	if !hasP && hasV && hasC {
		pUW = (vUV * cUA) / 1_000_000
	}
	watts := float64(pUW) / 1e6
	pwrLabel := "Bat"
	if watts < 0.05 {
		if rw, ok := readRaplWatts(); ok && rw > 0 {
			watts = rw
			pwrLabel = "Sys"
		} else if out := strings.TrimSpace(runCmd("sudo", "-n", "/run/current-system/sw/bin/cat", "/sys/class/powercap/intel-rapl:1/energy_uj")); out != "" {
			if cur, err := strconv.ParseInt(out, 10, 64); err == nil {
				now := time.Now().UnixNano()
				sf := "/tmp/waybar_rapl_prev.json"
				var prev struct {
					E int64 `json:"e"`
					T int64 `json:"t"`
				}
				if raw, err := os.ReadFile(sf); err == nil {
					_ = json.Unmarshal(raw, &prev)
				}
				raw, _ := json.Marshal(struct {
					E int64 `json:"e"`
					T int64 `json:"t"`
				}{cur, now})
				_ = os.WriteFile(sf, raw, 0644)
				if prev.T > 0 && now > prev.T && cur >= prev.E {
					watts = (float64(cur-prev.E) / 1e6) / (float64(now-prev.T) / 1e9)
					pwrLabel = "Sys"
				}
			}
		}
	}
	eNow, hasEN := readInt64(b + "/energy_now")
	eFull, hasEF := readInt64(b + "/energy_full")
	eDes, hasED := readInt64(b + "/energy_full_design")
	tStr := st
	if pUW > 100_000 && hasEN {
		if st == "Discharging" {
			hrs := float64(eNow) / float64(pUW)
			tStr = fmt.Sprintf("%dh %02dm left", int(hrs), int((hrs-float64(int(hrs)))*60))
		} else if st == "Charging" && hasEF && eFull > eNow {
			hrs := float64(eFull-eNow) / float64(pUW)
			tStr = fmt.Sprintf("%dh %02dm full", int(hrs), int((hrs-float64(int(hrs)))*60))
		}
	}
	chg := st == "Charging"
	icons := []string{"󰁺", "󰁼", "󰁾", "󰂀", "󰁹"}
	icon := icons[min(4, cap/20)]
	if chg {
		icon = "󰂄"
	} else if st == "Full" || st == "Not charging" {
		icon = "󰚥"
	}
	h, _ := readInt64(b + "/cycle_count")
	hlth := 0
	if hasEF && hasED && eDes > 0 {
		hlth = int(math.Round(float64(eFull*100) / float64(eDes)))
	}
	tlpMode := "TLP BAT"
	if pwr := readStr("/run/tlp/last_pwr"); pwr != "" {
		if pwr == "0" {
			tlpMode = "TLP AC"
		}
	} else if readStr("/sys/class/power_supply/AC/online") == "1" {
		tlpMode = "AC (no-tlp)"
	} else {
		tlpMode = "BAT (no-tlp)"
	}
	if prof := readStr("/sys/firmware/acpi/platform_profile"); prof != "" {
		shortProf := map[string]string{
			"low-power":   "low",
			"balanced":    "bal",
			"performance": "perf",
		}[prof]
		if shortProf == "" {
			shortProf = prof
		}
		tlpMode += " · " + shortProf
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">BAT</span> %s <span color="%s">%02d%%</span> <span color="#bb9af7">%s</span>`,
			makeBar(cap, 13, batColor(cap, chg)), batColor(cap, chg), cap, tlpMode),
		sepTitle(33, tStr),
		fmt.Sprintf(`<span color="#a9b1d6">%-4s</span> <span color="#e0af68">%-10s</span> <span color="#414868">│</span> <span color="#a9b1d6">Volt</span> <span color="#cfc9c2">%.2f V</span>`,
			pwrLabel, fmt.Sprintf("%.2f W", watts), float64(vUV)/1e6),
		fmt.Sprintf(`<span color="#a9b1d6">Cap </span> <span color="#cfc9c2">%-10s</span> <span color="#414868">│</span> <span color="#a9b1d6">Hlth</span> <span color="#9ece6a">%02d%% (%d)</span>`,
			fmt.Sprintf("%.1f/%.1fW", float64(eNow)/1e6, float64(eFull)/1e6), hlth, h),
	}
	cls := "normal"
	if chg {
		cls = "charging"
	} else if cap <= 15 {
		cls = "critical"
	} else if cap <= 35 {
		cls = "warning"
	}
	emit(fmt.Sprintf("%s %02d", icon, cap), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}
func runNet() {
	rt := runCmd("ip", "-4", "route", "show", "default")
	iface, gw := "", "none"
	if m := regexp.MustCompile(`dev\s+(\S+)`).FindStringSubmatch(rt); len(m) > 1 {
		iface = m[1]
	}
	if m := regexp.MustCompile(`via\s+(\S+)`).FindStringSubmatch(rt); len(m) > 1 {
		gw = m[1]
	}
	if iface == "" {
		emit("\uf071", "<tt><span color=\"#f7768e\">Offline</span>\n"+sep(32)+"\n<span color=\"#565f89\">No default route</span></tt>", "disconnected")
		return
	}
	ipAddr := "none"
	if m := regexp.MustCompile(`inet\s+(\S+)`).FindStringSubmatch(runCmd("ip", "-4", "-o", "addr", "show", "dev", iface)); len(m) > 1 {
		ipAddr = strings.Split(m[1], "/")[0]
	}
	rxB, _ := readInt64("/sys/class/net/" + iface + "/statistics/rx_bytes")
	txB, _ := readInt64("/sys/class/net/" + iface + "/statistics/tx_bytes")
	var vpns []string
	for _, line := range strings.Split(runCmd("ip", "-4", "-o", "addr", "show"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 {
			for _, p := range []string{"wg", "tun", "tap", "ppp", "tailscale", "vortix"} {
				if strings.HasPrefix(f[1], p) {
					vpns = append(vpns, f[1])
					break
				}
			}
		}
	}
	iw := runCmd("iw", "dev", iface, "link")
	iwd := ""
	if !strings.Contains(iw, "Connected to") {
		iwd = runCmd("iwctl", "station", iface, "show")
	}
	var rows []string
	icon, cls := "\uf0c1", "ethernet"
	if strings.Contains(iw, "Connected to") || strings.Contains(iwd, "Connected network") {
		ssid := "Wi-Fi"
		if m := regexp.MustCompile(`SSID:\s*(.+)`).FindStringSubmatch(iw); len(m) > 1 {
			ssid = strings.TrimSpace(m[1])
		} else if m := regexp.MustCompile(`Connected network\s+(.+)`).FindStringSubmatch(iwd); len(m) > 1 {
			ssid = strings.TrimSpace(m[1])
		}
		dbm := -65
		if m := regexp.MustCompile(`signal:\s*(-?\d+)\s*dBm`).FindStringSubmatch(iw); len(m) > 1 {
			dbm, _ = strconv.Atoi(m[1])
		} else if m := regexp.MustCompile(`RSSI\s+(-?\d+)\s*dBm`).FindStringSubmatch(iwd); len(m) > 1 {
			dbm, _ = strconv.Atoi(m[1])
		}
		pct := max(0, min(100, 2*(dbm+100)))
		sc := "#9ece6a"
		if pct < 40 {
			sc = "#f7768e"
		} else if pct < 70 {
			sc = "#e0af68"
		}
		rows = append(rows,
			fmt.Sprintf(`<span color="#7dcfff">Wi-Fi</span> %s <span color="%s">%3d%%</span> <span color="#bb9af7">%s</span>`,
				makeBar(pct, 10, sc), sc, pct, html.EscapeString(truncStr(ssid, 13))),
			sep(36),
			fmt.Sprintf(`<span color="#a9b1d6">Iface</span> <span color="#cfc9c2">%-12s</span> <span color="#414868">│</span> <span color="#a9b1d6">Sig</span> <span color="#cfc9c2">%d dBm</span>`,
				html.EscapeString(iface), dbm),
		)
		icon, cls = "\uf1eb", "wifi"
	} else {
		speed := readStr("/sys/class/net/" + iface + "/speed")
		spdStr := "Up"
		if speed != "" && speed != "-1" {
			spdStr = speed + "M"
		}
		rows = append(rows,
			fmt.Sprintf(`<span color="#7dcfff">Net</span> <span color="#9ece6a">Connected</span> <span color="#414868">·</span> <span color="#bb9af7">%s</span> <span color="#a9b1d6">(%s)</span>`,
				html.EscapeString(iface), spdStr),
			sep(36),
		)
	}
	rows = append(rows,
		fmt.Sprintf(`<span color="#a9b1d6">IP</span> <span color="#7aa2f7">%-15s</span> <span color="#414868">│</span> <span color="#a9b1d6">RX</span> <span color="#9ece6a">%s</span>`, ipAddr, fmtBytesShort(uint64(rxB))),
		fmt.Sprintf(`<span color="#a9b1d6">GW</span> <span color="#cfc9c2">%-15s</span> <span color="#414868">│</span> <span color="#a9b1d6">TX</span> <span color="#e0af68">%s</span>`, gw, fmtBytesShort(uint64(txB))),
	)
	if len(vpns) > 0 {
		rows = append(rows, fmt.Sprintf(`<span color="#a9b1d6">VPN</span> <span color="#9ece6a">%s</span>`, html.EscapeString(strings.Join(vpns, ", "))))
		icon = `<span color="#9ece6a"></span> ` + icon
		cls += " vpn"
	}
	emit(icon, "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func runAudio() {
	getVol := func(t string) (int, bool) {
		out := runCmd("wpctl", "get-volume", t)
		vol := 0
		if m := regexp.MustCompile(`Volume:\s*([\d.]+)`).FindStringSubmatch(out); len(m) > 1 {
			v, _ := strconv.ParseFloat(m[1], 64)
			vol = int(math.Round(v * 100))
		}
		return vol, strings.Contains(out, "[MUTED]")
	}
	getName := func(t string) string {
		cf := "/tmp/waybar_audio_name_" + strings.Trim(t, "@")
		if st, err := os.Stat(cf); err == nil && time.Since(st.ModTime()) < 15*time.Second {
			if b, err := os.ReadFile(cf); err == nil && len(b) > 0 {
				return string(b)
			}
		}
		out := runCmd("wpctl", "inspect", t)
		for _, k := range []string{"node.nick", "node.description", "device.description"} {
			if m := regexp.MustCompile(k + `\s*=\s*"([^"]+)"`).FindStringSubmatch(out); len(m) > 1 {
				_ = os.WriteFile(cf, []byte(m[1]), 0644)
				return m[1]
			}
		}
		return "Default Audio"
	}
	sVol, sMute := getVol("@DEFAULT_AUDIO_SINK@")
	mVol, mMute := getVol("@DEFAULT_AUDIO_SOURCE@")
	sName, mName := getName("@DEFAULT_AUDIO_SINK@"), getName("@DEFAULT_AUDIO_SOURCE@")

	col := "#9ece6a"
	if sMute {
		col = "#565f89"
	} else if sVol > 100 {
		col = "#f7768e"
	} else if sVol >= 70 {
		col = "#e0af68"
	}
	text, cls, sSt := fmt.Sprintf("\uf026 %02d", sVol), "muted", `<span color="#f7768e">Muted</span>`
	if !sMute {
		ic := "\uf028"
		if sVol == 0 {
			ic = "\uf026"
		} else if sVol < 50 {
			ic = "\uf027"
		}
		text, cls = fmt.Sprintf("%s %02d", ic, sVol), "normal"
		if sVol > 100 {
			cls = "boost"
		}
		sSt = fmt.Sprintf(`<span color="%s">%02d%%</span>`, col, sVol)
	}
	mCol := "#9ece6a"
	mSt := fmt.Sprintf(`<span color="#9ece6a">%02d%%</span>`, mVol)
	if mMute {
		mCol = "#565f89"
		mSt = `<span color="#f7768e">Muted</span>`
		text = `<span color="#f7768e"></span> ` + text
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">Out</span> %s %s`, makeBar(min(100, sVol), 18, col), sSt),
		fmt.Sprintf(`<span color="#bb9af7">%s</span>`, html.EscapeString(truncStr(sName, 28))),
		sep(28),
		fmt.Sprintf(`<span color="#7dcfff">Mic</span> %s %s`, makeBar(min(100, mVol), 18, mCol), mSt),
		fmt.Sprintf(`<span color="#cfc9c2">%s</span>`, html.EscapeString(truncStr(mName, 28))),
	}
	emit(text, "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func scanDirsBg() {
	lockFile := "/tmp/waybar_dir_scan.lock"
	if st, err := os.Stat(lockFile); err == nil && time.Since(st.ModTime()) < 15*time.Minute {
		return
	}
	_ = os.WriteFile(lockFile, []byte("1"), 0644)
	defer os.Remove(lockFile)

	type cacheData struct {
		Ts    int64             `json:"ts"`
		Bytes map[string]uint64 `json:"bytes"`
	}
	saveCache := func(m map[string]uint64) {
		if b, err := json.Marshal(cacheData{Ts: time.Now().Unix(), Bytes: m}); err == nil {
			_ = os.WriteFile("/tmp/waybar_dir_bytes.json.tmp", b, 0644)
			_ = os.Rename("/tmp/waybar_dir_bytes.json.tmp", "/tmp/waybar_dir_bytes.json")
		}
	}
	saveCache(map[string]uint64{})

	homeDir, _ := os.UserHomeDir()
	dirs := map[string][]string{
		"Home":  {"-n", "19", "ionice", "-c", "3", "du", "-sxb", "--exclude=.cache", homeDir},
		"Cache": {"-n", "19", "ionice", "-c", "3", "du", "-sxb", filepath.Join(homeDir, ".cache")},
	}
	res := map[string]uint64{}
	for k, args := range dirs {
		out, _ := exec.Command("nice", args...).Output()
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) > 0 {
			if f := strings.Fields(lines[len(lines)-1]); len(f) >= 1 {
				if sz, err := strconv.ParseUint(f[0], 10, 64); err == nil {
					res[k] = sz
				}
			}
		}
	}
	saveCache(res)
}

func dirBytesCached() map[string]uint64 {
	sf := "/tmp/waybar_dir_bytes.json"
	type cacheData struct {
		Ts    int64             `json:"ts"`
		Bytes map[string]uint64 `json:"bytes"`
	}
	var c cacheData
	if b, err := os.ReadFile(sf); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if c.Bytes == nil {
		c.Bytes = map[string]uint64{}
	}
	if time.Now().Unix()-c.Ts >= 900 {
		if exe, err := os.Executable(); err == nil {
			_ = exec.Command(exe, "disk-scan").Start()
		}
	}
	return c.Bytes
}

func diskColor(pct int) string {
	if pct >= 85 {
		return "#f7768e"
	}
	if pct >= 70 {
		return "#e0af68"
	}
	return "#9ece6a"
}

func runDisk() {
	statFS := func(path string) (used, total uint64, pct int) {
		var st syscall.Statfs_t
		if err := syscall.Statfs(path, &st); err != nil || st.Blocks == 0 {
			return 0, 0, 0
		}
		total = st.Blocks * uint64(st.Bsize)
		avail := st.Bavail * uint64(st.Bsize)
		if total > avail {
			used = total - avail
		}
		pct = int(math.Round(float64(used*100) / float64(total)))
		return
	}

	rUsed, rTot, rPct := statFS("/")
	bUsed, bTot, bPct := statFS("/boot")

	nvmeTemp := "N/A"
	hwmons, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, hw := range hwmons {
		if readStr(hw+"/name") == "nvme" {
			if t, ok := readInt64(hw + "/temp1_input"); ok {
				nvmeTemp = fmt.Sprintf("%d°C", t/1000)
				break
			}
		}
	}

	var rSect, wSect int64
	for _, line := range strings.Split(readStr("/proc/diskstats"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 10 && (f[2] == "nvme0n1" || f[2] == "sda" || f[2] == "vda") {
			rSect, _ = strconv.ParseInt(f[5], 10, 64)
			wSect, _ = strconv.ParseInt(f[9], 10, 64)
			break
		}
	}
	now := time.Now().UnixNano()
	sf := "/tmp/waybar_disk_prev.json"
	var prev struct {
		R int64 `json:"r"`
		W int64 `json:"w"`
		T int64 `json:"t"`
	}
	if b, err := os.ReadFile(sf); err == nil {
		_ = json.Unmarshal(b, &prev)
	}
	if b, err := json.Marshal(struct {
		R int64 `json:"r"`
		W int64 `json:"w"`
		T int64 `json:"t"`
	}{rSect, wSect, now}); err == nil {
		_ = os.WriteFile(sf, b, 0644)
	}
	rRate, wRate := "0.0M/s", "0.0M/s"
	if prev.T > 0 && now > prev.T && rSect >= prev.R && wSect >= prev.W {
		dt := float64(now-prev.T) / 1e9
		rRate = fmt.Sprintf("%.1fM/s", (float64(rSect-prev.R)*512.0/1048576.0)/dt)
		wRate = fmt.Sprintf("%.1fM/s", (float64(wSect-prev.W)*512.0/1048576.0)/dt)
	}

	dBytes := dirBytesCached()
	dirRow := func(label, col string, bytes uint64) string {
		if bytes == 0 {
			return fmt.Sprintf(`<span color="%s">%-5s</span> %s <span color="#a9b1d6">  …  …</span>`,
				col, label, makeBar(0, 11, col))
		}
		pct := 0
		if rTot > 0 {
			pct = int(math.Round(float64(bytes*100) / float64(rTot)))
		}
		return fmt.Sprintf(`<span color="%s">%-5s</span> %s <span color="#cfc9c2">%02d%% %s</span>`,
			col, label, makeBar(pct, 11, col), pct, fmtBytesShort(bytes))
	}
	gens, _ := filepath.Glob("/nix/var/nix/profiles/system-*-link")
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">%-5s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"Root", makeBar(rPct, 11, diskColor(rPct)), diskColor(rPct), rPct, fmtBytesShort(rUsed), fmtBytesShort(rTot)),
		fmt.Sprintf(`<span color="#bb9af7">%-5s</span> %s <span color="%s">%02d%%</span> <span color="#cfc9c2">%s/%s</span>`,
			"Boot", makeBar(bPct, 11, diskColor(bPct)), diskColor(bPct), bPct, fmtBytesShort(bUsed), fmtBytesShort(bTot)),
		dirRow("Home", "#7aa2f7", dBytes["Home"]),
		dirRow("Store", "#e0af68", func() uint64 {
			h, c := dBytes["Home"], dBytes["Cache"]
			if (h > 0 || c > 0) && rUsed > h+c {
				return rUsed - h - c
			}
			return 0
		}()),
		dirRow("Cache", "#9ece6a", dBytes["Cache"]),
		sep(35),
		fmt.Sprintf(`<span color="#a9b1d6">Read </span> <span color="#9ece6a">%-9s</span> <span color="#414868">│</span> <span color="#a9b1d6">Temp</span> <span color="#bb9af7">%s</span>`,
			rRate, nvmeTemp),
		fmt.Sprintf(`<span color="#a9b1d6">Write</span> <span color="#e0af68">%-9s</span> <span color="#414868">│</span> <span color="#a9b1d6">Gens</span> <span color="#cfc9c2">%d</span>`,
			wRate, len(gens)),
	}
	cls := "normal"
	if rPct >= 85 {
		cls = "critical"
	} else if rPct >= 75 {
		cls = "warning"
	}
	emit(fmt.Sprintf("󰋊 %02d", rPct), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func runLang() {
	short, full, comp := "us", "English (US)", "sway"
	if os.Getenv("NIRI_SOCKET") != "" {
		comp = "niri"
		out := runCmd("niri", "msg", "-j", "keyboard-layouts")
		var res struct {
			Names      []string `json:"names"`
			CurrentIdx int      `json:"current_idx"`
		}
		if json.Unmarshal([]byte(out), &res) == nil && res.CurrentIdx >= 0 && res.CurrentIdx < len(res.Names) {
			full = res.Names[res.CurrentIdx]
		}
	} else {
		out := runCmd("swaymsg", "-t", "get_inputs", "-r")
		var inputs []struct {
			Type            string `json:"type"`
			XkbActiveLayout string `json:"xkb_active_layout_name"`
		}
		if json.Unmarshal([]byte(out), &inputs) == nil {
			for _, in := range inputs {
				if in.Type == "keyboard" && in.XkbActiveLayout != "" {
					full = in.XkbActiveLayout
					break
				}
			}
		}
	}
	low := strings.ToLower(full)
	if strings.Contains(low, "russian") || strings.Contains(low, "рус") {
		short = "ru"
	} else if len(low) >= 2 {
		short = low[:2]
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(Output{
		Text:    short,
		Tooltip: fmt.Sprintf("<b>Layout (%s):</b> %s\n<i>Click to switch</i>", comp, html.EscapeString(full)),
		Class:   short,
	})
}

func toggleLang() {
	if os.Getenv("NIRI_SOCKET") != "" {
		_ = exec.Command("niri", "msg", "action", "switch-layout", "next").Run()
	} else {
		_ = exec.Command("swaymsg", "input", "type:keyboard", "xkb_switch_layout", "next").Run()
	}
	_ = exec.Command("pkill", "-RTMIN+11", "-x", ".waybar-wrapped").Run()
}

func runBuild() {
	var active []string
	comms, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, cp := range comms {
		comm := readStr(cp)
		pid := filepath.Base(filepath.Dir(cp))
		rawCmd, err := os.ReadFile(filepath.Dir(cp) + "/cmdline")
		if err != nil || len(rawCmd) == 0 {
			continue
		}
		args := strings.Fields(strings.ReplaceAll(string(rawCmd), "\x00", " "))
		cmdStr := strings.Join(args, " ")

		matched := false
		switch comm {
		case "nh", "nixos-rebuild", "nix-build", "nix-shell", "nix-collect-garbage", "nix-store":
			matched = true
		case "nix":
			for _, sub := range []string{" build", " develop", " shell", " eval", " store", " flake", " copy"} {
				if strings.Contains(cmdStr, sub) {
					matched = true
					break
				}
			}
		case "flatpak":
			for _, sub := range []string{" update", " install", " uninstall"} {
				if strings.Contains(cmdStr, sub) {
					matched = true
					break
				}
			}
		}
		if matched {
			active = append(active, fmt.Sprintf("<span color='#a9b1d6'>[%s]</span> %s", pid, html.EscapeString(truncStr(cmdStr, 46))))
		}
	}
	if len(active) > 0 {
		tip := "<b>Active Nix / System tasks:</b>\n" + strings.Join(active, "\n") + "\n\n<i>LMB: nix-daemon log • RMB: nh clean</i>"
		emit("NIX", tip, "building")
		return
	}
	emit("", "", "idle")
}
func runRec() {
	if exec.Command("pgrep", "-x", "wf-recorder").Run() == nil {
		emit("● REC", "<b>Screen recording active</b>\n<i>Click to stop</i>", "recording")
		return
	}
	emit("", "", "idle")
}

func runSys() {
	aiActive := exec.Command("systemctl", "--user", "is-active", "-q", "llama-server").Run() == nil
	_, genErr := os.Stat("/tmp/llama_generating")
	aiGen := aiActive && genErr == nil
	if aiActive && !aiGen {
		c := http.Client{Timeout: 100 * time.Millisecond}
		if resp, err := c.Get("http://" + "127.0.0.1" + ":8080/slots"); err == nil {
			var slots []struct {
				IsProcessing bool `json:"is_processing"`
			}
			if json.NewDecoder(resp.Body).Decode(&slots) == nil {
				for _, s := range slots {
					if s.IsProcessing {
						aiGen = true
						break
					}
				}
			}
			resp.Body.Close()
		}
	}

	uFile := "/tmp/waybar_sys_units.json"
	var uCache struct {
		Ts int64 `json:"ts"`
		N  int   `json:"n"`
	}
	if b, err := os.ReadFile(uFile); err == nil {
		_ = json.Unmarshal(b, &uCache)
	}
	if time.Now().Unix()-uCache.Ts >= 10 {
		sysF := len(strings.Fields(runCmd("systemctl", "--failed", "--no-legend", "--plain"))) / 5
		usrF := len(strings.Fields(runCmd("systemctl", "--user", "--failed", "--no-legend", "--plain"))) / 5
		uCache.Ts = time.Now().Unix()
		uCache.N = sysF + usrF
		if b, err := json.Marshal(uCache); err == nil {
			_ = os.WriteFile(uFile, b, 0644)
		}
	}
	totalFailed := uCache.N

	class := "inactive"
	aiState := "<span color='#a9b1d6'>stopped (on-demand)</span>"
	if aiGen {
		class = "generating"
		aiState = "<span color='#bb9af7'>generating tokens…</span>"
	} else if aiActive {
		class = "active"
		aiState = "<span color='#7dcfff'>running in RAM</span>"
	}
	if totalFailed > 0 {
		class = "critical"
	}

	unitLine := fmt.Sprintf("<span color='#9ece6a'>0 failed units</span>")
	if totalFailed > 0 {
		unitLine = fmt.Sprintf("<span color='#f7768e'>%d failed units</span>", totalFailed)
	}

	tip := fmt.Sprintf("<b>Local AI (llama-server):</b> %s\n<b>Systemd:</b> %s\n<i>LMB: toggle AI • RMB: systemctl-tui</i>", aiState, unitLine)

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(Output{
		Text:    "❄",
		Tooltip: tip,
		Class:   class,
	})
}

func runLangWatch() {
	runLang()
	if os.Getenv("NIRI_SOCKET") != "" {
		cmd := exec.Command("niri", "msg", "event-stream")
		stdout, err := cmd.StdoutPipe()
		if err == nil && cmd.Start() == nil {
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				if strings.Contains(sc.Text(), "KeyboardLayoutSwitched") {
					runLang()
				}
			}
		}
		return
	}
	sock := os.Getenv("SWAYSOCK")
	if sock == "" {
		return
	}
	for {
		conn, err := net.Dial("unix", sock)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		payload := []byte(`["input"]`)
		hdr := make([]byte, 14)
		copy(hdr[:6], "i3-ipc")
		binary.LittleEndian.PutUint32(hdr[6:10], uint32(len(payload)))
		binary.LittleEndian.PutUint32(hdr[10:14], 2) // SUBSCRIBE
		_, _ = conn.Write(append(hdr, payload...))
		for {
			h := make([]byte, 14)
			if _, err := conn.Read(h); err != nil {
				break
			}
			sz := binary.LittleEndian.Uint32(h[6:10])
			evType := binary.LittleEndian.Uint32(h[10:14])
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
				runLang()
			}
		}
		conn.Close()
		time.Sleep(500 * time.Millisecond)
	}
}

func runAudioWatch() {
	runAudio()
	for {
		cmd := exec.Command("pactl", "subscribe")
		stdout, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			time.Sleep(time.Second)
			continue
		}
		sc := bufio.NewScanner(stdout)
		var lastEmit time.Time
		for sc.Scan() {
			line := sc.Text()
			if strings.Contains(line, "on sink") || strings.Contains(line, "on source") || strings.Contains(line, "on server") {
				if time.Since(lastEmit) >= 40*time.Millisecond {
					runAudio()
					lastEmit = time.Now()
				}
			}
		}
		_ = cmd.Wait()
		time.Sleep(500 * time.Millisecond)
	}
}


func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	switch os.Args[1] {
	case "cpu":
		runCPU()
	case "mem":
		runMem()
	case "bat":
		runBat()
	case "bat-watch":
		runBat()
		go func() {
			for range time.Tick(15 * time.Second) {
				runBat()
			}
		}()
		cmd := exec.Command("udevadm", "monitor", "--kernel", "--subsystem-match=power_supply")
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
		if stdout, err := cmd.StdoutPipe(); err == nil && cmd.Start() == nil {
			buf := make([]byte, 4096)
			var timer *time.Timer
			for {
				n, err := stdout.Read(buf)
				if n > 0 {
					if timer != nil {
						timer.Stop()
					}
					timer = time.AfterFunc(200*time.Millisecond, runBat)
				}
				if err != nil {
					break
				}
			}
		}
	case "net":
		runNet()
	case "net-watch":
		runNet()
		go func() {
			for range time.Tick(30 * time.Second) {
				runNet()
			}
		}()
		cmd := exec.Command("ip", "monitor", "link", "address", "route")
		cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
		if stdout, err := cmd.StdoutPipe(); err == nil && cmd.Start() == nil {
			buf := make([]byte, 4096)
			var timer *time.Timer
			for {
				n, err := stdout.Read(buf)
				if n > 0 {
					if timer != nil {
						timer.Stop()
					}
					timer = time.AfterFunc(300*time.Millisecond, runNet)
				}
				if err != nil {
					break
				}
			}
		}
	case "audio":
		runAudio()
	case "disk":
		runDisk()
	case "disk-scan":
		scanDirsBg()
	case "sys":
		runSys()
	case "lang":
		runLang()
	case "lang-watch":
		runLangWatch()
	case "audio-watch":
		runAudioWatch()
	case "lang-next":
		toggleLang()
	case "rec":
		runRec()
	case "build":
		runBuild()
	}
}
