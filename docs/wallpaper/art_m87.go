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

type PlasmaParticle struct {
	R, BaseAng, Speed, Size, Temp float64
}

func generateDisk(n int) []PlasmaParticle {
	rng := rand.New(rand.NewSource(2019))
	pts := make([]PlasmaParticle, n)
	for i := 0; i < n; i++ {
		// Орбиты от фотонного кольца (r=118) до внешнего края диска (r=275)
		u := math.Pow(rng.Float64(), 1.35)
		r := 118.0 + u*157.0
		// Кеплеровская угловая скорость ~ r^(-1.5)
		speed := 2.4 * math.Pow(130.0/r, 1.3)
		pts[i] = PlasmaParticle{
			R:       r,
			BaseAng: rng.Float64() * 2 * math.Pi,
			Speed:   speed,
			Size:    1.1 + rng.Float64()*1.8,
			Temp:    1.0 - u,
		}
	}
	return pts
}

func renderFrame(filename string, disk []PlasmaParticle, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := w/2, h/2+15
	boxW, boxH := 580.0, 660.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW

	e := easeOutCubic(p)
	spinPhase := p * math.Pi * 1.65
	jetGrow := math.Min(1.0, p/0.85)

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <radialGradient id="photonRing" cx="50%%" cy="50%%" r="50%%">
      <stop offset="58%%" stop-color="#000000" stop-opacity="1"/>
      <stop offset="72%%" stop-color="#7dcfff" stop-opacity="0.95"/>
      <stop offset="82%%" stop-color="#7aa2f7" stop-opacity="0.45"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="jetTop" x1="0%%" y1="100%%" x2="0%%" y2="0%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.65"/>
      <stop offset="60%%" stop-color="#bb9af7" stop-opacity="0.22"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="jetBot" x1="0%%" y1="0%%" x2="0%%" y2="100%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.45"/>
      <stop offset="60%%" stop-color="#7aa2f7" stop-opacity="0.15"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </linearGradient>
    <filter id="softGlow" x="-20%%" y="-20%%" width="140%%" height="140%%">
      <feGaussianBlur stdDeviation="3.5" result="blur"/>
      <feMerge>
        <feMergeNode in="blur"/>
        <feMergeNode in="SourceGraphic"/>
      </feMerge>
    </filter>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	// Угловые скобки и шкала углового масштаба (microarcseconds)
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
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">-80 μas (WEST)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">SHADOW DIAMETER: 42 ± 3 μas</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">+80 μas (EAST)</text>`+"\n", endX, by1+34)

	// ЛЕВАЯ ПАНЕЛЬ: ПАСПОРТ СВЕРХМАССИВНОЙ ЧЁРНОЙ ДЫРЫ M87*
	lx, lw, ly := 145.0, 410.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">EVENT HORIZON TELESCOPE // EHT</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">M87* (POWEHI)</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">SUPERMASSIVE KERR BLACK HOLE</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"HOST GALAXY", "MESSIER 87 (NGC 4486)"},
		{"CONSTELLATION", "VIRGO CLUSTER (RA 12h 30m)"},
		{"EQUATORIAL DEC", "+12° 23' 28.04\" (J2000)"},
		{"DISTANCE", "53.5 MILLION LY (16.4 Mpc)"},
		{"BLACK HOLE MASS", "(6.5 ± 0.7) × 10⁹ M☉"},
		{"SCHWARZSCHILD R_s", "1.92 × 10¹⁰ km (128.4 AU)"},
		{"PHOTON RING", "b_c = √27 GM/c² (42 μas)"},
		{"SPIN PARAMETER", "a* = 0.90 ± 0.05 (PROGRADE)"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	// Профиль яркости поперечного сечения тени (Brightness Cross-Section) слева снизу
	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">BRIGHTNESS TEMPERATURE PROFILE</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var profPath string
	for i := 0; i <= 140; i++ {
		k := float64(i) / 140.0
		px := lx + k*lw
		// Два пика фотонного кольца (левый усилен эффектом Доплера) и глубокий провал тени в центре
		leftPeak := 84.0 * math.Exp(-math.Pow((k-0.31)/0.065, 2))
		rightPeak := 56.0 * math.Exp(-math.Pow((k-0.69)/0.065, 2))
		py := (profY + 118) - (leftPeak + rightPeak)
		if i == 0 {
			profPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			profPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", profPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">T_b ≈ 6 × 10⁹ K  |  DOPPLER BEAMING: 3.4x</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-24, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	// ПРАВАЯ ПАНЕЛЬ: ТЕЛЕМЕТРИЯ ГЛОБАЛЬНОГО ИНТЕРФЕРОМЕТРА EHT
	rx, rw, ry := endX+115.0, 410.0, startY-15
	statusText := fmt.Sprintf("VLBI CORRELATION: %03.0f%%", e*100)
	statusCol := "#e0af68"
	if p >= 0.99 {
		statusText = "IMAGE RECONSTRUCTED // 1.3 mm"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">EARTH-SIZED VLBI ARRAY // 8 STATIONS</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="26" font-weight="bold" letter-spacing="2">λ = 1.30 mm</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"OBSERVING FREQ", "230.0 GHz (MILLIMETER)"},
		{"VIRTUAL APERTURE", "10,700 km (EARTH DIAMETER)"},
		{"ANGULAR RESOLUTION", "20.0 μas (DIFFRACTION)"},
		{"ATOMIC CLOCK SYNC", "HYDROGEN MASER (10⁻¹⁵)"},
		{"RAW DATA CAPTURED", "5.0 PETABYTES (HELIUM HDD)"},
		{"COMPACT FLUX", "0.66 ± 0.16 Jy @ 230 GHz"},
		{"JET INCLINATION", "17° TO LINE OF SIGHT"},
		{"RELATIVISTIC JET", "5,000 LY  |  γ ≈ 6.0 (0.98c)"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1.2">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="1">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	// Спектр синхротронного излучения справа снизу
	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">SYNCHROTRON FLUX SPECTRUM (GHz)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	bars := 36
	barW := (rw - 24) / float64(bars)
	for b := 0; b < bars; b++ {
		k := float64(b) / float64(bars-1)
		// Синхротронный пик в миллиметровом диапазоне (около 230 ГГц)
		fluxH := 18.0 + 74.0*math.Exp(-math.Pow((k-0.55)/0.28, 2))
		bx := rx + 12 + float64(b)*barW
		by := (specY + 120) - fluxH
		col := "#292e42"
		op := 0.30
		if k <= e {
			op = 0.88
			if math.Abs(k-0.55) < 0.12 {
				col = "#7dcfff"
			} else if fluxH > 45 {
				col = "#7aa2f7"
			} else {
				col = "#bb9af7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, barW*0.68, fluxH, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">PEAK BAND: 230 GHz  |  POLARIZATION: 15%%</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+24, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, `  </g>`)

	// ЦЕНТРАЛЬНАЯ ВИЗУАЛИЗАЦИЯ M87*: РЕЛЯТИВИСТСКИЙ ДЖЕТ, ЛИНЗИРОВАННЫЙ ДИСК И ТЕНЬ ДЫРЫ
	jetH := 295.0 * jetGrow
	// Релятивистский джет (вдоль оси, наклонённой на -17°)
	fmt.Fprintf(f, `  <g transform="translate(%.1f, %.1f) rotate(-17)">`+"\n", cx, cy)
	fmt.Fprintf(f, `    <polygon points="-5,0 5,0 24,%.1f -24,%.1f" fill="url(#jetTop)"/>`+"\n", -jetH, -jetH)
	fmt.Fprintf(f, `    <polygon points="-4,0 4,0 16,%.1f -16,%.1f" fill="url(#jetBot)"/>`+"\n", jetH*0.75, jetH*0.75)

	// 1. Задняя полусфера диска, искривлённая гравитационной линзой над и под тенью дыры (эффект Гаргантюа)
	for _, pt := range disk {
		ang := pt.BaseAng + spinPhase*pt.Speed
		// Отрисовываем дальнюю дугу (sin(ang) < 0) как верхнюю и нижнюю линзированные арки
		if math.Sin(ang) < 0 {
			x := pt.R * math.Cos(ang)
			// Гравитационное отклонение лучей огибает радиус тени R_shadow = 108
			bend := math.Sqrt(math.Max(0, 1.0-(x*x)/(pt.R*pt.R)))
			yTop := -(104.0 + (pt.R-115.0)*0.42) * bend
			yBot := (104.0 + (pt.R-115.0)*0.34) * bend

			// Доплеровское усиление: левая сторона (x < 0) движется к нам и светит ярче
			doppler := 0.55 + 0.45*(-x/pt.R)
			col := "#7aa2f7"
			if doppler > 0.72 {
				col = "#7dcfff"
			} else if doppler < 0.42 {
				col = "#bb9af7"
			}
			fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
				x, yTop, pt.Size*0.95, col, doppler*0.75*e)
			fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
				x, yBot, pt.Size*0.85, col, doppler*0.55*e)
		}
	}

	// 2. Тень чёрной дыры и светящееся фотонное кольцо (Photon Ring)
	fmt.Fprintf(f, `    <circle cx="0" cy="0" r="134" fill="url(#photonRing)" opacity="%.2f"/>`+"\n", e)
	fmt.Fprintf(f, `    <circle cx="0" cy="0" r="98" fill="#000000" stroke="#7dcfff" stroke-width="1.6" stroke-opacity="%.2f" filter="url(#softGlow)"/>`+"\n", 0.85*e)

	// 3. Передняя экваториальная плоскость аккреционного диска (перекрывает нижнюю часть тени)
	tilt := 0.28
	for _, pt := range disk {
		ang := pt.BaseAng + spinPhase*pt.Speed
		if math.Sin(ang) >= 0 {
			x := pt.R * math.Cos(ang)
			y := pt.R * math.Sin(ang) * tilt
			doppler := 0.55 + 0.45*(-x/pt.R)
			col := "#7aa2f7"
			if doppler > 0.72 {
				col = "#7dcfff"
			} else if doppler < 0.42 {
				col = "#bb9af7"
			}
			// Вытянутые дуги-треки плазмы вдоль орбиты
			ang2 := ang + 0.08*pt.Speed
			x2 := pt.R * math.Cos(ang2)
			y2 := pt.R * math.Sin(ang2) * tilt
			fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%.1f" stroke-opacity="%.2f" stroke-linecap="round"/>`+"\n",
				x, y, x2, y2, col, pt.Size*1.15, doppler*0.88*e)
		}
	}

	fmt.Fprintln(f, `  </g>
</svg>`)
}

func main() {
	disk := generateDisk(680)
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/m87_frames")
		os.MkdirAll("/tmp/m87_frames", 0755)
		animFrames := 75
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/m87_frames/f_%03d.svg", idx), disk, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/m87_final.svg", disk, 1.0)
}
