package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

func renderFrame(filename string, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := 620.0, 415.0 // Центр магнетара смещён влево-вверх для асимметричной компоновки

	e := easeOutCubic(p)
	spin := p * math.Pi * 2.0

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <radialGradient id="coreGlow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#ffffff"/>
      <stop offset="22%%" stop-color="#7dcfff"/>
      <stop offset="55%%" stop-color="#bb9af7" stop-opacity="0.35"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="beamGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7dcfff" stop-opacity="0.65"/>
      <stop offset="100%%" stop-color="#7dcfff" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="flareGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7aa2f7"/>
      <stop offset="18%%" stop-color="#f7768e"/>
      <stop offset="45%%" stop-color="#bb9af7"/>
      <stop offset="100%%" stop-color="#7dcfff"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	// ВЕРХНИЙ ТЕХНИЧЕСКИЙ КОЛОНТИТУЛ ВО ВСЮ ШИРИНУ
	fmt.Fprintf(f, `    <text x="110" y="78" fill="#f7768e" font-size="11" letter-spacing="3">SOFT GAMMA REPEATER // EXTREME QED REGIME</text>
    <text x="110" y="110" fill="#c0caf5" font-size="28" font-weight="bold" letter-spacing="2">SGR 1806-20</text>
    <text x="360" y="110" fill="#bb9af7" font-size="14" letter-spacing="1.5">B_surface = 2.0 × 10¹⁵ G  |  SAGITTARIUS (50,000 LY)</text>
    <text x="1810" y="110" fill="#9ece6a" font-size="13" text-anchor="end" letter-spacing="1.5">CRUST FRACTURE EVENT: 27 DEC 2004</text>
    <line x1="110" y1="126" x2="1810" y2="126" stroke="#292e42" stroke-width="1.2"/>
`)

	// 1. ЛЕВАЯ/ЦЕНТРАЛЬНАЯ ЗОНА: СКРУЧЕННАЯ 3D-МАГНИТОСФЕРА МАГНЕТАРА
	// Поворот магнитной оси (наклон 28° + прецессия)
	tiltAng := -0.48 + 0.08*math.Sin(spin)
	fmt.Fprintf(f, `    <g transform="translate(%.1f, %.1f) rotate(%.2f)">`+"\n", cx, cy, tiltAng*180/math.Pi)

	// Полярные конусы рентгеновского/гамма-излучения вдоль магнитной оси
	beamLen := 320.0 * (0.4 + 0.6*e)
	fmt.Fprintf(f, `      <polygon points="0,0 %.1f,-42 %.1f,42" fill="url(#beamGrad)"/>`+"\n", beamLen, beamLen)
	fmt.Fprintf(f, `      <polygon points="0,0 %.1f,-42 %.1f,42" fill="url(#beamGrad)" transform="rotate(180)"/>`+"\n", beamLen, beamLen)

	// Магнитные дипольные петли r = R_max * sin^2(theta) с тороидальным скручиванием (twist)
	shells := []float64{95, 145, 200, 260, 325}
	for sIdx, rMax := range shells {
		// Рисуем 4 азимутальных плоскости для 3D-объёма
		for plane := 0; plane < 4; plane++ {
			phi := float64(plane)*(math.Pi/2.0) + spin*0.35
			projScale := math.Cos(phi)
			if math.Abs(projScale) < 0.15 {
				continue
			}
			var pathD string
			steps := 90
			for i := 0; i <= steps; i++ {
				theta := 0.14 + (float64(i)/float64(steps))*(math.Pi-0.28)
				r := rMax * math.Pow(math.Sin(theta), 2)
				// Скручивание силовых линий у полюсов (характерно для магнетаров)
				twist := 0.35 * math.Sin(2*theta) * math.Sin(phi)
				x := r * math.Cos(theta)
				y := r * math.Sin(theta) * (projScale + twist*0.3)
				if i == 0 {
					pathD = fmt.Sprintf("M %.1f %.1f", x, y)
				} else {
					pathD += fmt.Sprintf(" L %.1f %.1f", x, y)
				}
			}
			col := "#7aa2f7"
			if sIdx == 0 || sIdx == 1 {
				col = "#7dcfff"
			} else if sIdx >= 3 {
				col = "#bb9af7"
			}
			op := (0.25 + 0.45*math.Abs(projScale)) * (0.35 + 0.65*e)
			fmt.Fprintf(f, `      <path d="%s" fill="none" stroke="%s" stroke-width="1.25" stroke-opacity="%.2f"/>`+"\n", pathD, col, op)

			// Бегущие релятивистские плазмоиды вдоль силовых линий
			if plane%2 == 0 {
				thetaP := 0.25 + math.Mod(p*1.6+float64(sIdx)*0.22, 1.0)*(math.Pi-0.5)
				rp := rMax * math.Pow(math.Sin(thetaP), 2)
				px := rp * math.Cos(thetaP)
				py := rp * math.Sin(thetaP) * projScale
				fmt.Fprintf(f, `      <circle cx="%.1f" cy="%.1f" r="2.6" fill="#7dcfff" fill-opacity="0.9"/>`+"\n", px, py)
			}
		}
	}

	// Ядро нейтронной звезды (R = 10 км, плотность 10^15 г/см3)
	fmt.Fprintf(f, `      <circle cx="0" cy="0" r="34" fill="url(#coreGlow)"/>`+"\n")
	fmt.Fprintf(f, `      <circle cx="0" cy="0" r="11" fill="#ffffff" stroke="#7dcfff" stroke-width="2"/>`+"\n")
	fmt.Fprintf(f, `    </g>`+"\n")

	// Выноски к ядру и магнитным петлям
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f 150,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", cx-14, cy-10, cx-160, cy-195, cy-195)
	fmt.Fprintf(f, `    <text x="150" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="1.5">NEUTRON CORE: R ≈ 10 km | M = 1.4 M☉</text>`+"\n", cy-203)
	fmt.Fprintf(f, `    <text x="150" y="%.0f" fill="#565f89" font-size="11">NUCLEAR PASTA CRUST: ρ ≈ 4 × 10¹⁴ g/cm³</text>`+"\n", cy-180)

	// 2. ПРАВАЯ ВЕРХНЯЯ ЗОНА: ПОЛЯРНАЯ ДИАГРАММА ИМПУЛЬСОВ (ROTATIONAL PHASE RADAR)
	rx, ry := 1230.0, 315.0
	radR := 115.0
	fmt.Fprintf(f, `    <text x="%.0f" y="162" fill="#bb9af7" font-size="11" letter-spacing="2.5">ROTATIONAL PULSE PROFILE (P = 7.5477 s)</text>`+"\n", rx-120)

	// Концентрические кольца и сектора полярного радара
	for _, rRing := range []float64{38, 76, 115} {
		fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#292e42" stroke-width="1"/>`+"\n", rx, ry, rRing)
	}
	for s := 0; s < 12; s++ {
		ang := float64(s) * math.Pi / 6.0
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#1f2335" stroke-width="1"/>`+"\n",
			rx, ry, rx+radR*math.Cos(ang), ry+radR*math.Sin(ang))
	}

	// Полярный лепесток интенсивности рентгеновского пучка
	var polarPath string
	for i := 0; i <= 180; i++ {
		ang := float64(i) * 2 * math.Pi / 180.0
		// Главный полюс и интерпульс с затухающими гармониками коры
		mainBeam := 82.0 * math.Exp(-math.Pow(math.Sin((ang-0.3)/2.0)/0.22, 2))
		subBeam := 48.0 * math.Exp(-math.Pow(math.Sin((ang-3.4)/2.0)/0.28, 2))
		ripple := 8.0 * math.Sin(ang*7.0)
		rr := 22.0 + (mainBeam+subBeam+ripple)*e
		px := rx + rr*math.Cos(ang)
		py := ry + rr*math.Sin(ang)
		if i == 0 {
			polarPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			polarPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s Z" fill="#7aa2f7" fill-opacity="0.16" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", polarPath)

	// Вращающийся луч фазы на радаре
	scanAng := spin - math.Pi/2
	fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#f7768e" stroke-width="1.4"/>`+"\n",
		rx, ry, rx+radR*math.Cos(scanAng), ry+radR*math.Sin(scanAng))
	fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="3" fill="#f7768e"/>`+"\n", rx, ry)

	// Компактная сводка параметров справа от радара
	tx := 1390.0
	stats := [][2]string{
		{"SPIN PERIOD", "7.547728 s"},
		{"SPIN-DOWN", "4.9 × 10⁻¹⁰ s/s"},
		{"AGE (τ_c)", "~240 YEARS"},
		{"PEAK FLUX", "20 erg/cm²/s"},
		{"ISOTROPIC E", "2 × 10⁴⁶ erg"},
		{"VACUUM BIREF.", "QED ACTIVE"},
	}
	sy := 215.0
	for _, st := range stats {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="1">%s</text>`+"\n", tx, sy, st[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="12" font-weight="bold">%s</text>`+"\n", tx+175, sy, st[1])
		sy += 34
	}

	// 3. ЛОГАРИФМИЧЕСКАЯ ШКАЛА МАГНИТНЫХ ПОЛЕЙ (GAUSS LOG-SCALE: 10^0 .. 10^16 G)
	scaleX, scaleY, scaleW := 1110.0, 505.0, 700.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">MAGNETIC FIELD STRENGTH LOG₁₀(B / GAUSS)</text>`+"\n", scaleX, scaleY-14)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#414868" stroke-width="2"/>`+"\n", scaleX, scaleY, scaleX+scaleW, scaleY)

	markers := []struct {
		exp   float64
		label string
		col   string
	}{
		{0, "EARTH (0.5G)", "#565f89"},
		{4, "MRI (10⁴G)", "#7aa2f7"},
		{8, "WHITE DWARF", "#7aa2f7"},
		{12, "PULSAR (10¹²G)", "#9ece6a"},
		{13.64, "QED SCHWINGER", "#e0af68"},
		{15.3, "SGR 1806-20", "#f7768e"},
	}
	for _, m := range markers {
		mx := scaleX + (m.exp/16.0)*scaleW
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="%s" stroke-width="2"/>`+"\n", mx, scaleY-8, mx, scaleY+8, m.col)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="%s" font-size="10" text-anchor="middle" letter-spacing="0.8">%s</text>`+"\n", mx, scaleY+24, m.col, m.label)
	}

	// 4. НИЖНЯЯ ШИРОКОФОРМАТНАЯ ПАНЕЛЬ: КРИВАЯ ГИГАНТСКОЙ ГАММА-ВСПЫШКИ (LIGHTCURVE 0..400 s)
	lcX, lcY, lcW, lcH := 110.0, 660.0, 1700.0, 290.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#f7768e" font-size="12" letter-spacing="2.5">GIANT FLARE GAMMA-RAY LIGHTCURVE (20–100 keV) // STARQUAKE CRUST RUPTURE</text>`+"\n", lcX, lcY-14)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#07080c" stroke="#292e42" stroke-width="1.2"/>`+"\n", lcX, lcY, lcW, lcH)

	// Горизонтальная сетка логарифмической интенсивности
	for g := 1; g <= 4; g++ {
		gy := lcY + (lcH/5.0)*float64(g)
		fmt.Fprintf(f, `    <line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#161824" stroke-width="1" stroke-dasharray="4,4"/>`+"\n", lcX, gy, lcX+lcW, gy)
	}

	var flarePath string
	samples := 420
	for i := 0; i <= samples; i++ {
		k := float64(i) / float64(samples)
		px := lcX + k*lcW
		var intensity float64
		if k < 0.08 {
			// Предвспышка (precursor)
			intensity = 0.04 + 0.06*math.Exp(-math.Pow((k-0.05)/0.012, 2))
		} else if k < 0.14 {
			// Острейший главный импульс разрыва коры (0.2 сек)
			intensity = 0.96 * math.Exp(-math.Pow((k-0.105)/0.014, 2))
		} else {
			// Затухающий хвост с пульсациями вращения магнетара (период 7.55 с)
			dt := k - 0.14
			env := 0.56 * math.Exp(-dt*2.4)
			rotMod := 0.65 + 0.35*math.Sin(dt*115.0) + 0.18*math.Cos(dt*230.0)
			intensity = 0.03 + env*rotMod
		}
		py := (lcY + lcH - 18) - intensity*(lcH-38)
		if i == 0 {
			flarePath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			flarePath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}

	// Заливка под кривой и сама кривая вспышки
	areaPath := fmt.Sprintf("%s L %.0f %.0f L %.0f %.0f Z", flarePath, lcX+lcW, lcY+lcH, lcX, lcY+lcH)
	fmt.Fprintf(f, `    <path d="%s" fill="url(#flareGrad)" fill-opacity="0.12"/>`+"\n", areaPath)
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="url(#flareGrad)" stroke-width="1.8"/>`+"\n", flarePath)

	// Аннотация главного пика
	peakX := lcX + 0.105*lcW
	fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#f7768e" stroke-width="1" stroke-dasharray="2,2"/>`+"\n", peakX, lcY+14, peakX, lcY+lcH)
	fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="#f7768e" font-size="11" letter-spacing="1.2">◀ MAIN SPIKE (0.2s): 10⁴⁷ erg/s (&gt; 250,000 YR SOLAR OUTPUT)</text>`+"\n", peakX+10, lcY+30)

	// Подписи оси времени снизу
	timeLabels := [][2]string{
		{"0.08", "t = 0s (RUPTURE)"},
		{"0.30", "+80s (PULSATING TAIL)"},
		{"0.60", "+200s (TRAPPED FIREBALL)"},
		{"0.92", "+380s (IONOSPHERE RECOVERY)"},
	}
	for _, tl := range timeLabels {
		var pos float64
		fmt.Sscanf(tl[0], "%f", &pos)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="1.2">%s</text>`+"\n", lcX+pos*lcW, lcY+lcH+22, tl[1])
	}

	fmt.Fprintln(f, "  </g>\n</svg>")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/mag_frames")
		os.MkdirAll("/tmp/mag_frames", 0755)
		animFrames := 90 // 3.0 сек плавного цикла вращения магнитосферы
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/mag_frames/f_%03d.svg", idx), p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/mag_final.svg", 1.0)
}
