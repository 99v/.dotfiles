package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

type PulseRow struct {
	YBase  float64
	Energy float64
	Points [][2]float64
}

func generateRows(w, h float64) []PulseRow {
	rng := rand.New(rand.NewSource(1967))
	rows, cols := 76, 150
	boxW, boxH := 560.0, 680.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28

	out := make([]PulseRow, rows)
	for r := 0; r < rows; r++ {
		yBase := startY + float64(r)*(boxH/float64(rows))
		p1, p2, p3 := 0.34+rng.Float64()*0.32, 0.42+rng.Float64()*0.16, 0.30+rng.Float64()*0.40
		h1, h2, h3 := 26.0+rng.Float64()*52.0, 18.0+rng.Float64()*42.0, 10.0+rng.Float64()*24.0

		pts := make([][2]float64, cols+1)
		var energySum float64
		for c := 0; c <= cols; c++ {
			u := float64(c) / float64(cols)
			x := startX + u*boxW
			env := math.Exp(-math.Pow((u-0.5)/0.21, 2))
			g1 := h1 * math.Exp(-math.Pow((u-p1)/0.042, 2))
			g2 := h2 * math.Exp(-math.Pow((u-p2)/0.028, 2))
			g3 := h3 * math.Exp(-math.Pow((u-p3)/0.055, 2))
			jitter := (rng.Float64() - 0.5) * 4.2
			amp := env * (g1 + g2 + g3 + jitter)
			if amp > 0 {
				energySum += amp
			}
			pts[c] = [2]float64{x, yBase - amp}
		}
		out[r] = PulseRow{YBase: yBase, Energy: energySum, Points: pts}
	}
	return out
}

func renderFrame(filename string, rows []PulseRow, animProgress float64) {
	w, h := 1920.0, 1080.0
	boxW, boxH := 560.0, 680.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	e := easeOutCubic(animProgress)
	activeRows := int(math.Round(float64(len(rows)) * e))

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <linearGradient id="wave" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#bb9af7"/>
      <stop offset="50%%" stop-color="#7aa2f7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'JetBrainsMono Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала фазы (сразу видимы, без фейда)
	bx0, by0 := startX-24, startY-48
	bx1, by1 := endX+24, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 10; i++ {
		tx := startX + (boxW/10.0)*float64(i)
		tickH := 5.0
		if i%5 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">PHASE -0.50 (-668 ms)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">MERIDIAN [0.00]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">PHASE +0.50 (+668 ms)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: АСТРОФИЗИЧЕСКИЙ ПАСПОРТ ОБЪЕКТА
	lx, lw, ly := 155.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">MULLARD RADIO ASTRONOMY OBS.</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">PSR B1919+21</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">CATALOG: CP 1919 // FIRST PULSAR</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"DISCOVERY DATE", "28 NOV 1967 (CAMBRIDGE)"},
		{"OBSERVERS", "BELL BURNELL &amp; HEWISH"},
		{"CONSTELLATION", "VULPECULA (RA 19h 21m)"},
		{"EQUATORIAL DEC", "+21° 53' 02.25\" (J2000)"},
		{"GALACTIC COORD", "l = 55.78°   b = +3.50°"},
		{"DISTANCE / PARALLAX", "2,283 LY  (0.70 kpc)"},
		{"NEUTRON CORE", "1.40 M☉  |  R ≈ 10.4 km"},
		{"MAGNETIC FIELD", "1.36 × 10¹² GAUSS"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">FOLDED PULSE WAVEFORM (MEAN)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var profPath string
	for i := 0; i <= 120; i++ {
		k := float64(i) / 120.0
		px := lx + k*lw
		py := (profY + 114) - 78*math.Exp(-math.Pow((k-0.48)/0.055, 2)) - 34*math.Exp(-math.Pow((k-0.57)/0.032, 2))
		if i == 0 {
			profPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			profPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", profPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">W50 = 31.4 ms   |   W10 = 42.1 ms</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-28, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	rx, rw, ry := endX+115.0, 410.0, startY-15
	statusText := fmt.Sprintf("ACQUIRING STACK: %02d / %02d", activeRows, len(rows))
	statusCol := "#e0af68"
	if activeRows >= len(rows) {
		statusText = "STATUS: PHASE LOCKED // 76 CYCLES"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">HAROLD CRAFT PLOT // ARECIBO</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">P₀ = 1.337301 s</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"ROTATION FREQ (ν)", "0.74777417 Hz"},
		{"SPIN-DOWN (Ṗ)", "1.34809 × 10⁻¹⁵ s/s"},
		{"SPIN-DOWN LOSS (Ė)", "2.26 × 10³¹ erg/s"},
		{"DISPERSION (DM)", "12.4370 pc cm⁻³"},
		{"RECEIVER FREQ", "408.0 MHz (BAND 4)"},
		{"FLUX DENSITY S408", "57.0 mJy (MEAN)"},
		{"STEP CADENCE", "1.33730119 s / LINE"},
		{"WINDOW DURATION", "101.63 SECONDS"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">SINGLE-PULSE INTENSITY (1..76)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	// Гистограмма реальной энергии по всем 76 строкам (зажигается по мере прорисовки волн)
	barW := (rw - 20) / float64(len(rows))
	for b := 0; b < len(rows); b++ {
		normE := math.Min(1.0, rows[b].Energy/1450.0)
		bh := 10.0 + normE*82.0
		bx := rx + 10 + float64(b)*barW
		by := (specY + 120) - bh
		col := "#292e42"
		op := 0.35
		if b < activeRows {
			op = 0.9
			if normE > 0.72 {
				col = "#7dcfff"
			} else if normE > 0.45 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, math.Max(1.8, barW*0.72), bh, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">NULLING FRACTION: 4.2%%  |  MODULATION: 1.84</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+28, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// Анимированная прорисовка только центральных волн пульсара
	for r := 0; r < activeRows; r++ {
		row := rows[r]
		var d string
		for c, pt := range row.Points {
			if c == 0 {
				d = fmt.Sprintf("M %.1f %.1f", pt[0], pt[1])
			} else {
				d += fmt.Sprintf(" L %.1f %.1f", pt[0], pt[1])
			}
		}
		fillPath := fmt.Sprintf("%s L %.1f %.1f L %.1f %.1f Z", d, endX, row.YBase+45, startX, row.YBase+45)
		op := 0.42 + 0.58*(float64(r)/float64(len(rows)))
		fmt.Fprintf(f, `  <path d="%s" fill="#000000" stroke="none"/>`+"\n", fillPath)
		fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="url(#wave)" stroke-width="1.55" stroke-opacity="%.2f"/>`+"\n", d, op)
	}
	fmt.Fprintln(f, `</svg>`)
}

func main() {
	rows := generateRows(1920.0, 1080.0)
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/pulsar_hud_frames")
		os.MkdirAll("/tmp/pulsar_hud_frames", 0755)
		animFrames := 70 // 2.33 сек прорисовка волн
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/pulsar_hud_frames/f_%03d.svg", idx), rows, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/pulsar_hud_final.svg", rows, 1.0)
}
