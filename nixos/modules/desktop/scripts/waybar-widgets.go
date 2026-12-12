package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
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

func makeBar(pct, width int, col string) string {
	pct = max(0, min(100, pct))
	filled := max(0, min(width, int(math.Round(float64(pct*width)/100.0))))
	return fmt.Sprintf(`<span color="%s">%s</span><span color="#414868">%s</span>`,
		col, strings.Repeat("█", filled), strings.Repeat("░", width-filled))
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
			dt := c.Total - p.Total
			di := c.Idle - p.Idle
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
	if f := strings.Fields(readStr("/proc/acpi/ibm/thermal")); len(f) >= 2 {
		temp = f[1] + "°C"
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
		freq = fmt.Sprintf("%.2f GHz", (fSum/float64(fCnt))/1e6)
	}

	load := ""
	if f := strings.Fields(readStr("/proc/loadavg")); len(f) >= 2 {
		load = f[0] + " " + f[1]
	}

	tot := usages["cpu"]
	sep := `<span color="#414868">` + strings.Repeat("─", 45) + `</span>`
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">ALL</span> %s <span color="%s">%3d%%</span>  <span color="#bb9af7">%s</span>  <span color="#7aa2f7">%s</span>`,
			makeBar(tot, 16, cpuColor(tot)), cpuColor(tot), tot, temp, freq),
		sep,
	}

	half := (len(cores) + 1) / 2
	for i := 0; i < half; i++ {
		u1 := usages[cores[i]]
		l := fmt.Sprintf(`<span color="#565f89">C%02d</span> %s <span color="%s">%3d%%</span>`, i, makeBar(u1, 8, cpuColor(u1)), cpuColor(u1), u1)
		if i+half < len(cores) {
			u2 := usages[cores[i+half]]
			r := fmt.Sprintf(`<span color="#565f89">C%02d</span> %s <span color="%s">%3d%%</span>`, i+half, makeBar(u2, 8, cpuColor(u2)), cpuColor(u2), u2)
			rows = append(rows, l+"   "+r)
		} else {
			rows = append(rows, l)
		}
	}

	rows = append(rows, sep, fmt.Sprintf(`<span color="#565f89">TOP CPU (load %s)</span>`, load))
	added := 0
	for _, line := range strings.Split(runCmd("ps", "-eo", "pcpu,comm", "--sort=-pcpu", "--no-headers"), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[1] == "ps" || f[1] == "waybar-widgets" {
			continue
		}
		pcpu, _ := strconv.ParseFloat(f[0], 64)
		name := f[1]
		if len(name) > 20 {
			name = name[:20]
		}
		rows = append(rows, fmt.Sprintf(`<span color="#7aa2f7">%5.1f%%</span>  %s`, pcpu/float64(ncpu), name))
		added++
		if added == 4 {
			break
		}
	}

	cls := "normal"
	if tot >= 85 {
		cls = "critical"
	} else if tot >= 60 {
		cls = "warning"
	}
	emit(fmt.Sprintf(" %d%%", tot), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
}

func fmtBytes(b uint64) string {
	gib := float64(b) / (1024 * 1024 * 1024)
	if gib >= 1.0 {
		return fmt.Sprintf("%.1f GiB", gib)
	}
	return fmt.Sprintf("%.0f MiB", float64(b)/(1024*1024))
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
		fmt.Sprintf(`<span color="#7dcfff">RAM </span> %s <span color="%s">%3d%%</span>  <span color="#cfc9c2">%s / %s</span>`,
			makeBar(mPct, 16, memColor(mPct)), memColor(mPct), mPct, fmtBytes(mUsed), fmtBytes(mTot)),
	}
	if sTot > 0 {
		rows = append(rows, fmt.Sprintf(`<span color="#bb9af7">SWAP</span> %s <span color="%s">%3d%%</span>  <span color="#cfc9c2">%s / %s</span>`,
			makeBar(sPct, 16, memColor(sPct)), memColor(sPct), sPct, fmtBytes(sUsed), fmtBytes(sTot)))
	}
	rows = append(rows, fmt.Sprintf(`<span color="#565f89">Cache/Buffers:</span> <span color="#cfc9c2">%s</span>`, fmtBytes(cached)))
	rows = append(rows, `<span color="#414868">`+strings.Repeat("─", 44)+`</span>`, `<span color="#565f89">TOP MEMORY (RSS)</span>`)

	added := 0
	for _, line := range strings.Split(runCmd("ps", "-eo", "rss,comm", "--sort=-rss", "--no-headers"), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		rss, _ := strconv.ParseUint(f[0], 10, 64)
		name := f[1]
		if len(name) > 20 {
			name = name[:20]
		}
		rows = append(rows, fmt.Sprintf(`<span color="#7aa2f7">%8s</span>  %s`, fmtBytes(rss*1024), name))
		added++
		if added == 4 {
			break
		}
	}

	cls := "normal"
	if mPct >= 85 {
		cls = "critical"
	} else if mPct >= 70 {
		cls = "warning"
	}
	emit(fmt.Sprintf(" %d%%", mPct), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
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
		emit(" AC", "No battery", "normal")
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
	eNow, hasEN := readInt64(b + "/energy_now")
	eFull, hasEF := readInt64(b + "/energy_full")
	eDes, hasED := readInt64(b + "/energy_full_design")
	if !hasEN {
		if cNow, ok := readInt64(b + "/charge_now"); ok && hasV {
			eNow, hasEN = (cNow*vUV)/1_000_000, true
			if cF, ok2 := readInt64(b + "/charge_full"); ok2 {
				eFull, hasEF = (cF*vUV)/1_000_000, true
			}
			if cD, ok2 := readInt64(b + "/charge_full_design"); ok2 {
				eDes, hasED = (cD*vUV)/1_000_000, true
			}
		}
	}
	tStr := ""
	if pUW > 100_000 && hasEN {
		if st == "Discharging" {
			hrs := float64(eNow) / float64(pUW)
			tStr = fmt.Sprintf("%dh %02dm left", int(hrs), int((hrs-float64(int(hrs)))*60))
		} else if st == "Charging" && hasEF && eFull > eNow {
			hrs := float64(eFull-eNow) / float64(pUW)
			tStr = fmt.Sprintf("%dh %02dm to full", int(hrs), int((hrs-float64(int(hrs)))*60))
		}
	}
	chg := st == "Charging"
	icons := []string{"", "", "", "", ""}
	icon := icons[min(4, cap/20)]
	if chg {
		icon = ""
	} else if st == "Full" || st == "Not charging" {
		icon = ""
	}
	pLine := fmt.Sprintf(`<span color="#565f89">Power  :</span> <span color="#e0af68">%.2f W</span>`, float64(pUW)/1e6)
	if tStr != "" {
		pLine += fmt.Sprintf(`  <span color="#7aa2f7">(%s)</span>`, tStr)
	}
	vLine := fmt.Sprintf(`<span color="#565f89">Voltage:</span> <span color="#cfc9c2">%.2f V</span>`, float64(vUV)/1e6)
	if hasEN && hasEF {
		vLine += fmt.Sprintf(`   <span color="#565f89">Energy:</span> <span color="#cfc9c2">%.1f/%.1f Wh</span>`, float64(eNow)/1e6, float64(eFull)/1e6)
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">BAT</span> %s <span color="%s">%3d%%</span>  <span color="#bb9af7">%s</span>`,
			makeBar(cap, 16, batColor(cap, chg)), batColor(cap, chg), cap, st),
		`<span color="#414868">` + strings.Repeat("-", 44) + `</span>`, pLine, vLine,
	}
	var extra []string
	if hasEF && hasED && eDes > 0 {
		h := int(math.Round(float64(eFull*100) / float64(eDes)))
		hc := "#9ece6a"
		if h < 65 {
			hc = "#f7768e"
		} else if h < 80 {
			hc = "#e0af68"
		}
		extra = append(extra, fmt.Sprintf(`<span color="#565f89">Health :</span> <span color="%s">%d%%</span>`, hc, h))
	}
	if cyc, ok := readInt64(b + "/cycle_count"); ok && cyc > 0 {
		extra = append(extra, fmt.Sprintf(`<span color="#565f89">Cycles :</span> <span color="#cfc9c2">%d</span>`, cyc))
	}
	if len(extra) > 0 {
		rows = append(rows, strings.Join(extra, "   "))
	}
	cls := "normal"
	if chg {
		cls = "charging"
	} else if cap <= 15 {
		cls = "critical"
	} else if cap <= 35 {
		cls = "warning"
	}
	emit(fmt.Sprintf("%s %d%%", icon, cap), "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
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
	sep := `<span color="#414868">` + strings.Repeat("-", 42) + `</span>`
	if iface == "" {
		emit("\uf071", `<tt><span color="#f7768e"><b>OFFLINE</b></span>`+"\n"+sep+"\n"+`<span color="#565f89">No default route</span></tt>`, "disconnected")
		return
	}
	ipAddr := "none"
	if m := regexp.MustCompile(`inet\s+(\S+)`).FindStringSubmatch(runCmd("ip", "-4", "-o", "addr", "show", "dev", iface)); len(m) > 1 {
		ipAddr = m[1]
	}
	var vpns []string
	for _, line := range strings.Split(runCmd("ip", "-4", "-o", "addr", "show"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 {
			for _, p := range []string{"wg", "tun", "tap", "ppp", "tailscale", "vortix"} {
				if strings.HasPrefix(f[1], p) {
					vpns = append(vpns, fmt.Sprintf("%s (%s)", f[1], f[3]))
					break
				}
			}
		}
	}
	iw := runCmd("iw", "dev", iface, "link")
	var rows []string
	icon, cls := "\uf0c1", "ethernet"
	if strings.Contains(iw, "Connected to") {
		ssid := "Wi-Fi"
		if m := regexp.MustCompile(`SSID:\s*(.+)`).FindStringSubmatch(iw); len(m) > 1 {
			ssid = strings.TrimSpace(m[1])
		}
		dbm := -70
		if m := regexp.MustCompile(`signal:\s*(-?\d+)\s*dBm`).FindStringSubmatch(iw); len(m) > 1 {
			dbm, _ = strconv.Atoi(m[1])
		}
		pct := max(0, min(100, 2*(dbm+100)))
		sc := "#9ece6a"
		if pct < 40 {
			sc = "#f7768e"
		} else if pct < 70 {
			sc = "#e0af68"
		}
		band, rate := "", ""
		if m := regexp.MustCompile(`freq:\s*(\d+)`).FindStringSubmatch(iw); len(m) > 1 {
			if fq, _ := strconv.Atoi(m[1]); fq >= 4900 {
				band = "5 GHz"
			} else if fq > 0 {
				band = "2.4 GHz"
			}
		}
		if m := regexp.MustCompile(`rx bitrate:\s*([\d.]+\s*\S+)`).FindStringSubmatch(iw); len(m) > 1 {
			rate = m[1]
		}
		rows = append(rows,
			fmt.Sprintf(`<span color="#7dcfff">WIFI</span> %s <span color="%s">%3d%%</span>  <span color="#bb9af7">%s</span>`, makeBar(pct, 14, sc), sc, pct, ssid),
			sep,
			fmt.Sprintf(`<span color="#565f89">Signal :</span> <span color="#cfc9c2">%d dBm</span>  <span color="#7aa2f7">%s</span>  <span color="#565f89">%s</span>`, dbm, band, rate),
		)
		icon, cls = "\uf1eb", "wifi"
	} else {
		rows = append(rows, fmt.Sprintf(`<span color="#7dcfff">ETH </span> <span color="#9ece6a"><b>CONNECTED</b></span>  <span color="#bb9af7">%s</span>`, iface), sep)
	}
	rows = append(rows,
		fmt.Sprintf(`<span color="#565f89">Iface  :</span> <span color="#cfc9c2">%s</span>  <span color="#7aa2f7">%s</span>`, iface, ipAddr),
		fmt.Sprintf(`<span color="#565f89">Gateway:</span> <span color="#cfc9c2">%s</span>`, gw),
	)
	if len(vpns) > 0 {
		rows = append(rows, fmt.Sprintf(`<span color="#565f89">Tunnel :</span> <span color="#9ece6a">%s</span>`, strings.Join(vpns, ", ")))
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
		out := runCmd("wpctl", "inspect", t)
		for _, k := range []string{"node.nick", "node.description", "device.description"} {
			if m := regexp.MustCompile(k + `\s*=\s*"([^"]+)"`).FindStringSubmatch(out); len(m) > 1 {
				return m[1]
			}
		}
		return "Default Audio"
	}
	sVol, sMute := getVol("@DEFAULT_AUDIO_SINK@")
	mVol, mMute := getVol("@DEFAULT_AUDIO_SOURCE@")
	sName, mName := getName("@DEFAULT_AUDIO_SINK@"), getName("@DEFAULT_AUDIO_SOURCE@")
	if len(sName) > 38 {
		sName = sName[:38]
	}
	if len(mName) > 24 {
		mName = mName[:24]
	}
	col := "#9ece6a"
	if sMute {
		col = "#565f89"
	} else if sVol > 100 {
		col = "#f7768e"
	} else if sVol >= 70 {
		col = "#e0af68"
	}
	text, cls, sSt := "\uf026 mute", "muted", `<span color="#f7768e">MUTED</span>`
	if !sMute {
		ic := "\uf028"
		if sVol == 0 {
			ic = "\uf026"
		} else if sVol < 50 {
			ic = "\uf027"
		}
		text, cls = fmt.Sprintf("%s %d%%", ic, sVol), "normal"
		if sVol > 100 {
			cls = "boost"
		}
		sSt = fmt.Sprintf(`<span color="%s">%3d%%</span>`, col, sVol)
	}
	mSt := fmt.Sprintf(`<span color="#9ece6a">%d%% (LIVE)</span>`, mVol)
	if mMute {
		mSt = `<span color="#f7768e">MUTED</span>`
	}
	rows := []string{
		fmt.Sprintf(`<span color="#7dcfff">OUT</span> %s %s`, makeBar(min(100, sVol), 16, col), sSt),
		fmt.Sprintf(`<span color="#565f89">Dev:</span> <span color="#bb9af7">%s</span>`, sName),
		`<span color="#414868">` + strings.Repeat("-", 44) + `</span>`,
		fmt.Sprintf(`<span color="#565f89">MIC:</span> %s  <span color="#cfc9c2">%s</span>`, mSt, mName),
	}
	emit(text, "<tt>"+strings.Join(rows, "\n")+"</tt>", cls)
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
	case "net":
		runNet()
	case "audio":
		runAudio()
	}
}
