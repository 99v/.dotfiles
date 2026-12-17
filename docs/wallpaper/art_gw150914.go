package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeInOutQuad(t float64) float64 {
	if t < 0.5 {
		return 2 * t * t
	}
	return 1 - math.Pow(-2*t+2, 2)/2
}

func renderFrame(filename string, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := w/2, h/2+15
	boxW, boxH := 580.0, 660.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	// Физические фазы события: 0..0.72 inspiral, 0.72 merger, 0.72..1.0 ringdown
	mergerT := 0.72
	inspiralFrac := math.Min(1.0, p/mergerT)
	merged := p >= mergerT

	// Текущая частота GW (35 Hz -> 250 Hz) и орбитальная скорость (0.25c -> 0.60c)
	curFreq := 35.0 + 215.0*math.Pow(inspiralFrac, 2.2)
	curVel := 0.25 + 0.35*math.Pow(inspiralFrac, 1.8)
	curSep := 360.0 * math.Pow(1.0-inspiralFrac, 0.65)
	if merged {
		curFreq = 250.0
		curVel = 0.60
		curSep = 0.0
	}

	waveRadius := 440.0 * (0.15 + 0.85*p)
	ampScale := 0.35 + 0.65*math.Sin(math.Min(1.0, p/0.85)*math.Pi*0.5)

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <linearGradient id="gwGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#bb9af7"/>
      <stop offset="50%%" stop-color="#7aa2f7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
    <radialGradient id="wellGlow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.35"/>
      <stop offset="60%%" stop-color="#7aa2f7" stop-opacity="0.10"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'JetBrainsMono Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала времени вокруг центрального блока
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
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">t - 0.15 s (INSPIRAL)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">ISCO MERGER [t = 0.00 s]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">t + 0.05 s (RINGDOWN)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: АСТРОФИЗИЧЕСКИЙ ПАСПОРТ И ДИНАМИКА СБЛИЖЕНИЯ
	lx, lw, ly := 145.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">LIGO SCIENTIFIC COLLABORATION</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">GW150914</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">BINARY BLACK HOLE MERGER // BBH</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"EVENT UTC", "14 SEP 2015 // 09:50:45"},
		{"COMPONENT MASSES", "35.6 M☉ + 30.6 M☉"},
		{"FINAL KERR BH", "62.2 M☉  (SPIN χ = 0.67)"},
		{"RADIATED ENERGY", "3.0 M☉c² (5.4 × 10⁴⁷ J)"},
		{"LUMINOSITY DIST.", "410 Mpc (~1.34 BLY | z=0.09)"},
		{"ORBITAL SEPARATION", fmt.Sprintf("%.0f km (%.1f R_s)", curSep, curSep/185.0)},
		{"TANGENTIAL VELOCITY", fmt.Sprintf("%.2f c (%.0f km/s)", curVel, curVel*299792)},
		{"GW FREQUENCY", fmt.Sprintf("%.1f Hz  |  QUADRUPOLE", curFreq)},
	}
	curY := ly + 102
	for idx, m := range leftMetrics {
		valCol := "#a9b1d6"
		if idx >= 5 {
			valCol = "#7dcfff" // живые параметры выделены цианом
		}
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, valCol, m[1])
		curY += 30
	}

	// Осциллограмма чирп-сигнала h(t) с живым курсором времени слева снизу
	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">NUMERICAL RELATIVITY STRAIN h(t)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#1f2335" stroke-width="1" stroke-dasharray="2,2"/>`+"\n", lx, profY+73, lx+lw, profY+73)

	var chirpPath string
	var cursorY float64
	for i := 0; i <= 200; i++ {
		k := float64(i) / 200.0
		px := lx + k*lw
		var strain float64
		if k < mergerT {
			tau := (mergerT + 0.03) - k
			amp := 0.11 / math.Pow(tau, 0.45)
			phase := 17.5 / math.Pow(tau, 0.55)
			strain = amp * math.Sin(phase)
		} else {
			dt := k - mergerT
			strain = 0.88 * math.Exp(-dt*17.0) * math.Cos(dt*135.0)
		}
		py := (profY + 73) - strain*41.0
		if math.Abs(k-p) <= 0.006 {
			cursorY = py
		}
		if i == 0 {
			chirpPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			chirpPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.5"/>`+"\n", chirpPath)

	// Живой маркер текущей фазы на осциллограмме
	cursorX := lx + p*lw
	fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#bb9af7" stroke-width="1" stroke-opacity="0.7"/>`+"\n", cursorX, profY+18, cursorX, profY+128)
	fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="3.2" fill="#bb9af7"/>`+"\n", cursorX, cursorY)

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">PEAK POWER: 3.6 × 10⁵⁶ erg/s (&gt; ALL STARS)</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-24, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	// ПРАВАЯ ПАНЕЛЬ: ТЕЛЕМЕТРИЯ ИНТЕРФЕРОМЕТРОВ LIGO
	rx, rw, ry := endX+115.0, 410.0, startY-15
	phaseLabel := "PHASE: INSPIRAL // ORBITAL DECAY"
	statusCol := "#e0af68"
	if p >= 0.99 {
		phaseLabel = "DETECTION: CONFIRMED // > 5.1 σ"
		statusCol = "#9ece6a"
	} else if merged {
		phaseLabel = "PHASE: KERR RINGDOWN // QUASINORMAL"
		statusCol = "#bb9af7"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">LASER INTERFEROMETER // aLIGO</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">h = 1.0 × 10⁻²¹</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, phaseLabel)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"DETECTORS ONLINE", "H1 (HANFORD) &amp; L1 (LIVINGSTON)"},
		{"BASELINE SEPARATION", "3,002 km (10.0 ms LIGHT)"},
		{"ARRIVAL TIME LAG", "Δt = 6.9 (+0.5 / -0.4) ms"},
		{"ARM CAVITY LENGTH", "4.00 km FABRY-PÉROT"},
		{"LASER WAVELENGTH", "1064 nm (Nd:YAG 200 W)"},
		{"MIRROR DISPLACEMENT", "ΔL ≈ 4 × 10⁻¹⁸ m (1/1000 p⁺)"},
		{"COMBINED SNR (ρ)", "24.0 (H1: 19.7 | L1: 13.3)"},
		{"FALSE ALARM RATE", "&lt; 1 PER 203,000 YEARS"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	// Спектрограмма чирпа (Time-Frequency Sweep) справа снизу
	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">CHIRP FREQUENCY SWEEP (35..250 Hz)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	bars := 36
	barW := (rw - 24) / float64(bars)
	var sweepCurve string
	for b := 0; b < bars; b++ {
		k := float64(b) / float64(bars-1)
		var freqH float64
		if k < mergerT {
			freqH = 12.0 + 78.0*math.Pow(k/mergerT, 2.3)
		} else {
			freqH = 90.0 * math.Exp(-(k-mergerT)*10.0)
		}
		bx := rx + 12 + float64(b)*barW
		by := (specY + 120) - freqH
		if b == 0 {
			sweepCurve = fmt.Sprintf("M %.1f %.1f", bx+barW*0.34, by)
		} else {
			sweepCurve += fmt.Sprintf(" L %.1f %.1f", bx+barW*0.34, by)
		}
		col := "#292e42"
		op := 0.30
		if k <= p {
			op = 0.88
			if freqH > 68 {
				col = "#7dcfff"
			} else if freqH > 35 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, barW*0.68, freqH, col, op)
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#c0caf5" stroke-width="1" stroke-opacity="0.45"/>`+"\n", sweepCurve)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">SIGNIFICANCE: 5.1 σ  |  MATCHED FILTER</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+24, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// ЦЕНТРАЛЬНАЯ 3D-СЕТКА ПРОСТРАНСТВА-ВРЕМЕНИ С КВАДРУПОЛЬНОЙ ГРАВИТАЦИОННОЙ ВОЛНОЙ
	rows := 52
	cols := 88
	gridW, gridD := 540.0, 520.0
	tilt := 0.56
	phaseSpin := p * math.Pi * 8.0

	for r := 0; r < rows; r++ {
		v := float64(r)/float64(rows-1) - 0.5
		zWorld := v * gridD
		var d string
		for c := 0; c <= cols; c++ {
			u := float64(c)/float64(cols) - 0.5
			xWorld := u * gridW
			dist := math.Hypot(xWorld, zWorld)
			ang := math.Atan2(zWorld, xWorld)

			// Гравитационная воронка в центре
			well := -72.0 * math.Exp(-(dist*dist)/(2*50.0*50.0)) * ampScale
			var ripple float64
			if dist > 20.0 && dist < waveRadius+45.0 {
				frontEnv := 1.0 - math.Max(0, math.Min(1, (dist-waveRadius)/45.0))
				spiral := math.Cos(2.0*ang - dist*0.072 + phaseSpin)
				decay := math.Exp(-dist * 0.0040)
				ripple = 25.0 * spiral * decay * frontEnv * ampScale
			}

			yWorld := well + ripple
			sx := cx + xWorld*(1.0-v*0.18)
			sy := cy + zWorld*tilt - yWorld
			if c == 0 {
				d = fmt.Sprintf("M %.1f %.1f", sx, sy)
			} else {
				d += fmt.Sprintf(" L %.1f %.1f", sx, sy)
			}
		}
		xLeft := cx - (gridW/2)*(1.0-v*0.18)
		xRight := cx + (gridW/2)*(1.0-v*0.18)
		yBase := cy + zWorld*tilt + 100
		fillPath := fmt.Sprintf("%s L %.1f %.1f L %.1f %.1f Z", d, xRight, yBase, xLeft, yBase)
		op := 0.30 + 0.70*(float64(r)/float64(rows))
		fmt.Fprintf(f, `  <path d="%s" fill="#000000" stroke="none"/>`+"\n", fillPath)
		fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="url(#gwGrad)" stroke-width="1.4" stroke-opacity="%.2f"/>`+"\n", d, op)
	}

	// Кольцо ISCO (последняя устойчивая орбита) на дне гравитационной воронки
	wellCenterY := cy + 44*ampScale
	fmt.Fprintf(f, `  <ellipse cx="%.1f" cy="%.1f" rx="46" ry="%.1f" fill="url(#wellGlow)" stroke="#7aa2f7" stroke-width="0.9" stroke-opacity="0.45" stroke-dasharray="3,3"/>`+"\n",
		cx, wellCenterY, 46*tilt)

	// Спиральные траектории сближения двух чёрных дыр и сами горизонты событий
	if !merged {
		sepPx := 38.0 * math.Pow(1.0-inspiralFrac, 0.65)
		bhAng := phaseSpin * 0.5
		for _, sign := range []float64{-1, 1} {
			// Короткий орбитальный шлейф за каждой чёрной дырой
			var trail string
			for step := 0; step <= 14; step++ {
				back := float64(step) * 0.09
				aTrail := bhAng - back
				rTrail := sepPx + float64(step)*1.2
				tx := cx + sign*rTrail*math.Cos(aTrail)
				ty := wellCenterY + sign*rTrail*math.Sin(aTrail)*tilt
				if step == 0 {
					trail = fmt.Sprintf("M %.1f %.1f", tx, ty)
				} else {
					trail += fmt.Sprintf(" L %.1f %.1f", tx, ty)
				}
			}
			fmt.Fprintf(f, `  <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.2" stroke-opacity="0.45"/>`+"\n", trail)

			bx := cx + sign*sepPx*math.Cos(bhAng)
			by := wellCenterY + sign*sepPx*math.Sin(bhAng)*tilt
			fmt.Fprintf(f, `  <circle cx="%.1f" cy="%.1f" r="6.2" fill="#000000" stroke="#7dcfff" stroke-width="1.8"/>`+"\n", bx, by)
		}
	} else {
		// Единая результирующая чёрная дыра Керра (62.2 M☉) с фотонным кольцом после слияния
		ringPulse := 1.0 + 0.15*math.Exp(-(p-mergerT)*18.0)*math.Cos((p-mergerT)*90.0)
		fmt.Fprintf(f, `  <circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="#bb9af7" stroke-width="1.2" stroke-opacity="0.65"/>`+"\n", cx, wellCenterY, 13.5*ringPulse)
		fmt.Fprintf(f, `  <circle cx="%.1f" cy="%.1f" r="9.2" fill="#000000" stroke="#7dcfff" stroke-width="2.2"/>`+"\n", cx, wellCenterY)
	}

	fmt.Fprintln(f, `</svg>`)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/gw_frames")
		os.MkdirAll("/tmp/gw_frames", 0755)
		animFrames := 75 // 2.5 сек динамики слияния + 5 сек удержания финала
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/gw_frames/f_%03d.svg", idx), p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/gw_final.svg", 1.0)
}
