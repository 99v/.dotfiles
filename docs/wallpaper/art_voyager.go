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
	sx, sy := 560.0, 395.0 // Положение Солнца (смещено влево для вытянутой гелиосферы вправо)

	e := easeOutCubic(p)
	pulsePhase := math.Mod(p*3.0, 1.0) // бегущие радиоимпульсы DSN к Земле

	f, _ := os.Create(filename)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <defs>
    <radialGradient id="sunGlow" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="#ffffff"/>
      <stop offset="25%%" stop-color="#e0af68"/>
      <stop offset="65%%" stop-color="#e0af68" stop-opacity="0.25"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </radialGradient>
    <linearGradient id="heliosphere" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7aa2f7" stop-opacity="0.14"/>
      <stop offset="70%%" stop-color="#bb9af7" stop-opacity="0.06"/>
      <stop offset="100%%" stop-color="#000000" stop-opacity="0"/>
    </linearGradient>
    <linearGradient id="velGrad" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#e0af68"/>
      <stop offset="35%%" stop-color="#7dcfff"/>
      <stop offset="100%%" stop-color="#bb9af7"/>
    </linearGradient>
  </defs>
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	// ВЕРХНИЙ ТЕХНИЧЕСКИЙ ЗАГОЛОВОК
	fmt.Fprintf(f, `    <text x="110" y="74" fill="#7dcfff" font-size="11" letter-spacing="3">NASA / JPL DEEP SPACE NETWORK // INTERSTELLAR MISSION</text>
    <text x="110" y="106" fill="#c0caf5" font-size="28" font-weight="bold" letter-spacing="2">VOYAGER 1 &amp; 2 // GRAND TOUR</text>
    <text x="680" y="106" fill="#bb9af7" font-size="14" letter-spacing="1.5">LAUNCH: AUG–SEP 1977  |  JUPITER–SATURN–URANUS–NEPTUNE</text>
    <text x="1810" y="106" fill="#9ece6a" font-size="13" text-anchor="end" letter-spacing="1.5">STATUS: INTERSTELLAR MEDIUM</text>
    <line x1="110" y1="122" x2="1810" y2="122" stroke="#292e42" stroke-width="1.2"/>
`)

	// 1. ГРАНИЦА ГЕЛИОСФЕРЫ И УДАРНАЯ ВОЛНА (TERMINATION SHOCK & HELIOPAUSE)
	// Параболическая оболочка гелиопаузы (встречный межзвёздный ветер слева, хвост вправо)
	fmt.Fprintf(f, `    <path d="M 1180,150 Q 210,160 210,395 Q 210,630 1180,640" fill="url(#heliosphere)" stroke="#414868" stroke-width="1.3" stroke-dasharray="5,4"/>`+"\n")
	fmt.Fprintf(f, `    <path d="M 1150,185 Q 265,195 265,395 Q 265,595 1150,605" fill="none" stroke="#292e42" stroke-width="1" stroke-dasharray="2,3"/>`+"\n")
	fmt.Fprintf(f, `    <text x="235" y="232" fill="#565f89" font-size="10" letter-spacing="1.5" transform="rotate(-48 235,232)">HELIOPAUSE (~121 AU)</text>`+"\n")
	fmt.Fprintf(f, `    <text x="292" y="255" fill="#414868" font-size="10" letter-spacing="1.5" transform="rotate(-46 292,255)">TERMINATION SHOCK (~94 AU)</text>`+"\n")

	// 2. ОРБИТЫ ПЛАНЕТ СОЛНЕЧНОЙ СИСТЕМЫ (перспективный наклон 0.55)
	tilt := 0.55
	planets := []struct {
		name string
		r    float64
		ang  float64
		col  string
		rad  float64
	}{
		{"EARTH (1 AU)", 42, 0.3, "#7dcfff", 3.0},
		{"JUPITER (5.2 AU)", 95, -0.75, "#e0af68", 5.5},
		{"SATURN (9.5 AU)", 148, -0.25, "#bb9af7", 4.8},
		{"URANUS (19.2 AU)", 205, 0.55, "#7dcfff", 4.0},
		{"NEPTUNE (30.1 AU)", 260, 1.05, "#7aa2f7", 4.0},
	}

	for _, pl := range planets {
		fmt.Fprintf(f, `    <ellipse cx="%.0f" cy="%.0f" rx="%.0f" ry="%.1f" fill="none" stroke="#1f2335" stroke-width="1.1"/>`+"\n",
			sx, sy, pl.r, pl.r*tilt)
		px := sx + pl.r*math.Cos(pl.ang)
		py := sy + pl.r*math.Sin(pl.ang)*tilt
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s"/>`+"\n", px, py, pl.rad, pl.col)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="#565f89" font-size="9" letter-spacing="0.8">%s</text>`+"\n", px+8, py+3, pl.name)
	}

	// Солнце в фокусе орбит
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="24" fill="url(#sunGlow)"/>`+"\n", sx, sy)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="6" fill="#ffffff"/>`+"\n", sx, sy)

	// 3. ГИПЕРБОЛИЧЕСКИЕ ТРАЕКТОРИИ VOYAGER 1 И VOYAGER 2
	// Voyager 1: Земля -> Юпитер -> Сатурн -> резкий уход вверх (+35 deg) за гелиопаузу
	v1Points := [][2]float64{
		{sx + 40, sy + 7},
		{sx + 69, sy - 35},
		{sx + 143, sy - 20},
		{sx + 260, sy - 95},
		{sx + 410, sy - 175},
		{sx + 560, sy - 235},
	}
	// Voyager 2: Земля -> Юпитер -> Сатурн -> Уран -> Нептун -> уход вниз (-48 deg)
	v2Points := [][2]float64{
		{sx + 38, sy + 11},
		{sx + 62, sy - 28},
		{sx + 135, sy - 12},
		{sx + 175, sy + 58},
		{sx + 130, sy + 124},
		{sx + 290, sy + 185},
		{sx + 470, sy + 225},
	}

	drawTrajectory := func(pts [][2]float64, col, label, distTag string, prog float64) {
		// Строим гладкую ломаную с интерполяцией текущей позиции зонда
		totalSegs := float64(len(pts) - 1)
		curPos := prog * totalSegs
		fullIdx := int(curPos)
		frac := curPos - float64(fullIdx)

		d := fmt.Sprintf("M %.1f %.1f", pts[0][0], pts[0][1])
		curX, curY := pts[0][0], pts[0][1]
		for i := 0; i < len(pts)-1; i++ {
			if i < fullIdx {
				d += fmt.Sprintf(" L %.1f %.1f", pts[i+1][0], pts[i+1][1])
				curX, curY = pts[i+1][0], pts[i+1][1]
			} else if i == fullIdx {
				curX = pts[i][0] + (pts[i+1][0]-pts[i][0])*frac
				curY = pts[i][1] + (pts[i+1][1]-pts[i][1])*frac
				d += fmt.Sprintf(" L %.1f %.1f", curX, curY)
				break
			}
		}

		// Пунктирный прогноз полной траектории
		var fullD string
		for i, pt := range pts {
			if i == 0 {
				fullD = fmt.Sprintf("M %.1f %.1f", pt[0], pt[1])
			} else {
				fullD += fmt.Sprintf(" L %.1f %.1f", pt[0], pt[1])
			}
		}
		fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="%s" stroke-width="1" stroke-opacity="0.22" stroke-dasharray="3,3"/>`+"\n", fullD, col)
		fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="%s" stroke-width="2.0"/>`+"\n", d, col)

		// Луч радиосвязи DSN от зонда обратно к Земле с бегущим импульсом
		earthX, earthY := sx+40, sy+7
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="0.8" stroke-opacity="0.25" stroke-dasharray="2,4"/>`+"\n",
			curX, curY, earthX, earthY, col)
		pktX := curX + (earthX-curX)*pulsePhase
		pktY := curY + (earthY-curY)*pulsePhase
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="2.2" fill="%s"/>`+"\n", pktX, pktY, col)

		// Маркер самого зонда
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="4.5" fill="#000000" stroke="%s" stroke-width="2"/>`+"\n", curX, curY, col)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="%s" font-size="11" font-weight="bold" letter-spacing="1">%s</text>`+"\n", curX+10, curY-4, col, label)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="#a9b1d6" font-size="10">%s</text>`+"\n", curX+10, curY+10, distTag)
	}

	drawTrajectory(v1Points, "#7dcfff", "VOYAGER 1", fmt.Sprintf("%.1f AU | 16.9 km/s", 1.0+168.4*e), e)
	drawTrajectory(v2Points, "#bb9af7", "VOYAGER 2", fmt.Sprintf("%.1f AU | 15.3 km/s", 1.0+141.2*e), e)

	// 4. ПРАВАЯ ВЕРХНЯЯ ПАНЕЛЬ: ТЕЛЕМЕТРИЯ БОРТОВЫХ СИСТЕМ И DSN
	rx, rw, ry := 1255.0, 555.0, 162.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="2.5">SPACECRAFT TELEMETRY // MHW-RTG &amp; S/X-BAND</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="440" fill="#07080c" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+14, rw)

	// Две карточки зондов внутри правой панели
	vRows := [][3]string{
		{"PARAMETER", "VOYAGER 1", "VOYAGER 2"},
		{"LAUNCH DATE", "05 SEP 1977", "20 AUG 1977"},
		{"HELIOCENTRIC DIST", "169.4 AU (25.3B km)", "142.2 AU (21.3B km)"},
		{"ONE-WAY LIGHT TIME", "23h 28m 14s", "19h 42m 08s"},
		{"HELIO VELOCITY", "16.99 km/s (3.58 AU/y)", "15.36 km/s (3.24 AU/y)"},
		{"ECLIPTIC INCLIN.", "+35.7° (NORTH)", "-48.2° (SOUTH)"},
		{"RTG POWER (Pu-238)", "224 W (470 W @ 1977)", "229 W (470 W @ 1977)"},
		{"TX POWER / FREQ", "22.4 W @ 8.42 GHz", "22.4 W @ 8.42 GHz"},
		{"RX SIGNAL AT DSN", "-158 dBm (10⁻¹⁹ W)", "-156 dBm (10⁻¹⁹ W)"},
		{"ACTIVE SENSORS", "MAG, PWS, CRS, LECP", "MAG, PWS, CRS, LECP, PLS"},
	}

	curY := ry + 44
	for i, row := range vRows {
		c0, c1, c2 := "#565f89", "#a9b1d6", "#a9b1d6"
		if i == 0 {
			c0, c1, c2 = "#565f89", "#7dcfff", "#bb9af7"
		}
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="11" letter-spacing="0.8">%s</text>`+"\n", rx+18, curY, c0, row[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="11" text-anchor="end">%s</text>`+"\n", rx+365, curY, c1, row[1])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="11" text-anchor="end">%s</text>`+"\n", rx+rw-18, curY, c2, row[2])
		if i == 0 {
			fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx+18, curY+10, rx+rw-18, curY+10)
			curY += 10
		}
		curY += 38
	}

	// 5. НИЖНЯЯ ШИРОКОФОРМАТНАЯ ДИАГРАММА: ГРАВИТАЦИОННЫЕ МАНЁВРЫ (VELOCITY vs DISTANCE)
	gx, gy, gw, gh := 110.0, 675.0, 1700.0, 275.0
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#e0af68" font-size="12" letter-spacing="2.5">GRAVITY ASSIST VELOCITY PROFILE // HELIOCENTRIC SPEED (km/s) vs DISTANCE (AU)</text>`+"\n", gx, gy-14)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="#07080c" stroke="#292e42" stroke-width="1.2"/>`+"\n", gx, gy, gw, gh)

	// Линия третьей космической скорости (Solar System Escape Velocity ~ sqrt(2*GM/r))
	var escPath string
	for i := 0; i <= 160; i++ {
		k := float64(i) / 160.0
		au := 1.0 + k*39.0
		vEsc := 42.1 / math.Sqrt(au)
		px := gx + k*gw
		py := (gy + gh - 20) - (vEsc/46.0)*(gh-40)
		if i == 0 {
			escPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			escPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#f7768e" stroke-width="1.2" stroke-dasharray="5,4" stroke-opacity="0.75"/>`+"\n", escPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#f7768e" font-size="10" letter-spacing="1">SOLAR ESCAPE VELOCITY v_esc(r)</text>`+"\n", gx+gw-260, gy+gh-46)

	// Ступенчатая кривая разгона Voyager 2 (Земля 36 -> Юпитер 5.2 AU -> Сатурн 9.5 AU -> Уран 19.2 AU -> Нептун 30.1 AU)
	flybys := [][2]float64{
		{1.0, 36.5},
		{2.5, 22.0},
		{5.0, 14.2},
		{5.3, 27.8}, // скачок скорости у Юпитера!
		{7.5, 21.5},
		{9.4, 17.5},
		{9.7, 24.4}, // скачок скорости у Сатурна!
		{14.5, 19.2},
		{19.0, 16.5},
		{19.4, 20.6}, // скачок скорости у Урана!
		{25.0, 18.2},
		{29.9, 16.4},
		{30.3, 19.4}, // скачок скорости у Нептуна!
		{40.0, 16.8},
	}

	var velPath string
	maxIdx := int(float64(len(flybys)-1) * e)
	for i := 0; i <= maxIdx; i++ {
		au, vel := flybys[i][0], flybys[i][1]
		px := gx + ((au-1.0)/39.0)*gw
		py := (gy + gh - 20) - (vel/46.0)*(gh-40)
		if i == 0 {
			velPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			velPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="url(#velGrad)" stroke-width="2.2"/>`+"\n", velPath)

	// Маркеры пиков гравитационных манёвров
	assistTags := []struct {
		au, vel float64
		label   string
	}{
		{5.3, 27.8, "▲ JUPITER ASSIST (+13.6 km/s)"},
		{9.7, 24.4, "▲ SATURN ASSIST (+6.9 km/s)"},
		{19.4, 20.6, "▲ URANUS ASSIST (+4.1 km/s)"},
		{30.3, 19.4, "▲ NEPTUNE FLYBY (+3.0 km/s)"},
	}
	for _, tag := range assistTags {
		px := gx + ((tag.au-1.0)/39.0)*gw
		py := (gy + gh - 20) - (tag.vel/46.0)*(gh-40)
		fmt.Fprintf(f, `    <circle cx="%.1f" cy="%.1f" r="3.5" fill="#7dcfff"/>`+"\n", px, py)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.1f" fill="#7dcfff" font-size="10" letter-spacing="0.8">%s</text>`+"\n", px+8, py-6, tag.label)
	}

	// Ось расстояний снизу (1 AU .. 40 AU)
	for _, auTick := range []float64{1, 5, 10, 15, 20, 25, 30, 35, 40} {
		tx := gx + ((auTick-1.0)/39.0)*gw
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, gy+gh, tx, gy+gh+7)
		fmt.Fprintf(f, `    <text x="%.1f" y="%.0f" fill="#565f89" font-size="10" text-anchor="middle">%.0f AU</text>`+"\n", tx, gy+gh+22, auTick)
	}

	fmt.Fprintln(f, "  </g>\n</svg>")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/voyager_frames")
		os.MkdirAll("/tmp/voyager_frames", 0755)
		animFrames := 90 // 3.0 сек полёта + 5 сек удержания финала
		var wg sync.WaitGroup
		sem := make(chan struct{}, runtime.NumCPU())
		for i := 0; i < animFrames; i++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(idx int) {
				defer wg.Done()
				defer func() { <-sem }()
				p := float64(idx) / float64(animFrames-1)
				renderFrame(fmt.Sprintf("/tmp/voyager_frames/f_%03d.svg", idx), p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderFrame("/tmp/voyager_final.svg", 1.0)
}
