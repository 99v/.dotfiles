package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime"
	"sync"
)

func easeOutCubic(t float64) float64 { return 1 - math.Pow(1-t, 3) }

// cmbField вычисляет псевдо-сферические гармоники реликтового излучения с пиком на l ~ 220 (~1 deg)
func cmbField(lon, lat float64) float64 {
	// Преобразуем сферические координаты (lon: -pi..pi, lat: -pi/2..pi/2) в 3D единичный вектор
	cosLat := math.Cos(lat)
	x := cosLat * math.Cos(lon)
	y := cosLat * math.Sin(lon)
	z := math.Sin(lat)

	// Суперпозиция пространственных волн разного мультипольного масштаба (l = 2..180)
	v := 0.0
	// Низкие мультиполи (квадруполь / октуполь)
	v += 0.35 * math.Sin(2.1*x+1.3*y) * math.Cos(1.9*z-0.7)
	v += 0.30 * math.Cos(3.4*y-2.2*z) * math.Sin(2.8*x+0.5)

	// Средние мультиполи
	v += 0.45 * math.Sin(7.5*x+5.2*z+0.8) * math.Cos(6.8*y-4.1*x)
	v += 0.42 * math.Cos(9.2*y+6.4*z-1.1) * math.Sin(8.1*x-5.9*z)

	// Первый акустический пик (~1 градус — мелкая зернистая структура)
	v += 0.55 * math.Sin(18.5*x-14.2*y+9.3*z) * math.Cos(16.1*y+13.7*z-0.4)
	v += 0.48 * math.Cos(24.0*x+19.5*z-11.2*y) * math.Sin(21.3*y-17.8*x+1.2)
	v += 0.32 * math.Sin(33.0*x+27.0*y-22.0*z)

	return math.Tanh(v * 1.15) // -1 .. +1 (соответствует -200 .. +200 uK)
}

// mollweideInverse переводит координаты внутри эллипса (u: -1..1, v: -1..1) в (lon, lat)
func mollweideInverse(u, v float64) (float64, float64, bool) {
	if u*u+v*v > 1.0 {
		return 0, 0, false
	}
	theta := math.Asin(v)
	lat := math.Asin((2.0*theta + math.Sin(2.0*theta)) / math.Pi)
	cosT := math.Cos(theta)
	if cosT < 1e-6 {
		return 0, lat, true
	}
	lon := math.Pi * u / cosT
	if math.Abs(lon) > math.Pi {
		return 0, 0, false
	}
	return lon, lat, true
}

func renderCMBMap(filename string, scanProgress float64) {
	mapW, mapH := 640, 320
	img := image.NewRGBA(image.Rect(0, 0, mapW, mapH))

	scanU := -1.0 + 2.05*scanProgress

	for py := 0; py < mapH; py++ {
		v := 1.0 - 2.0*(float64(py)+0.5)/float64(mapH) // +1 сверху, -1 снизу
		for px := 0; px < mapW; px++ {
			u := 2.0*(float64(px)+0.5)/float64(mapW) - 1.0 // -1 слева, +1 справа
			lon, lat, ok := mollweideInverse(u, v)
			if !ok {
				continue
			}

			// Тонкая координатная сетка Мольвейде (каждые 30° по долготе и широте)
			degLon := math.Abs(lon * 180.0 / math.Pi)
			degLat := math.Abs(lat * 180.0 / math.Pi)
			isGrid := math.Mod(degLon, 30.0) < 0.85 || math.Mod(degLat, 30.0) < 0.85

			if u > scanU {
				// Неотсканированная область: видна только тёмная координатная сетка
				if isGrid {
					img.SetRGBA(px, py, color.RGBA{41, 46, 66, 255})
				}
				continue
			}

			val := cmbField(lon, lat) // -1 (холодные пятна) .. +1 (тёплые пятна)
			var r, g, b float64
			if val < 0 {
				// Холодные флуктуации: тёмно-синий -> циановый (#7dcfff)
				k := -val
				r = 18 + 107*k
				g = 28 + 179*k
				b = 62 + 193*k
			} else {
				// Тёплые флуктуации: лавандовый (#bb9af7) -> янтарный (#e0af68)
				k := val
				r = 45 + 179*k
				g = 32 + 143*k
				b = 85 + 35*k
			}

			// Яркий фронт сканирующего луча Planck
			if scanProgress < 0.99 {
				distToScan := scanU - u
				if distToScan >= 0 && distToScan < 0.035 {
					boost := (1.0 - distToScan/0.035) * 140.0
					r = math.Min(255, r+boost)
					g = math.Min(255, g+boost)
					b = math.Min(255, b+boost)
				}
			}

			if isGrid {
				r = r*0.75 + 25
				g = g*0.75 + 30
				b = b*0.75 + 48
			}

			// Внешняя кайма эллипса
			if u*u+v*v > 0.985 {
				r, g, b = 122, 162, 247
			}

			img.SetRGBA(px, py, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}

	f, _ := os.Create(filename)
	png.Encode(f, img)
	f.Close()
}

func renderSVG(svgFile, mapPngFile string, p float64) {
	w, h := 1920.0, 1080.0
	cx, cy := w/2, h/2+15
	boxW, boxH := 660.0, 660.0
	startX, startY := (w-boxW)/2, (h-boxH)/2+28
	endX := startX + boxW
	e := easeOutCubic(p)

	f, _ := os.Create(svgFile)
	defer f.Close()

	ns := "http" + "://www." + "w3.org/" + "2000/svg"
	fmt.Fprintf(f, `<svg xmlns="%s" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">
  <rect width="100%%" height="100%%" fill="#000000"/>
  <g font-family="'IntoneMono Nerd Font', 'Iosevka Nerd Font', monospace">
`, ns, w, h, w, h)

	bx0, by0 := startX-20, startY-48
	bx1, by1 := endX+20, startY+boxH+18
	fmt.Fprintf(f, `    <path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f M %.0f %.0f L %.0f %.0f L %.0f %.0f" fill="none" stroke="#414868" stroke-width="1.4"/>`+"\n",
		bx0, by0+16, bx0, by0, bx0+16, by0,
		bx1-16, by0, bx1, by0, bx1, by0+16,
		bx0, by1-16, bx0, by1, bx0+16, by1,
		bx1-16, by1, bx1, by1, bx1, by1-16)

	for i := 0; i <= 12; i++ {
		tx := startX + (boxW/12.0)*float64(i)
		tickH := 5.0
		if i%3 == 0 {
			tickH = 9.0
		}
		fmt.Fprintf(f, `    <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#565f89" stroke-width="1"/>`+"\n", tx, by1+10, tx, by1+10+tickH)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" letter-spacing="2">l = +180° (ANTICENTER)</text>`+"\n", startX, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" text-anchor="middle" letter-spacing="2">GALACTIC CENTER [l = 0°, b = 0°]</text>`+"\n", w/2, by1+34)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="end" letter-spacing="2">l = -180°</text>`+"\n", endX, by1+34)

	mapX, mapY := cx-320, cy-185
	fmt.Fprintf(f, `    <image x="%.0f" y="%.0f" width="640" height="320" href="%s"/>`+"\n", mapX, mapY, mapPngFile)
	fmt.Fprintf(f, `    <ellipse cx="%.0f" cy="%.0f" rx="320" ry="160" fill="none" stroke="#7aa2f7" stroke-width="1.3" stroke-opacity="0.8"/>`+"\n", cx, mapY+160)

	barY := mapY + 355
	fmt.Fprintf(f, `    <defs><linearGradient id="cmbScale" x1="0%%" y1="0%%" x2="100%%" y2="0%%">
      <stop offset="0%%" stop-color="#7dcfff"/>
      <stop offset="50%%" stop-color="#1a1b26"/>
      <stop offset="100%%" stop-color="#e0af68"/>
    </linearGradient></defs>`+"\n")
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="360" height="8" rx="2" fill="url(#cmbScale)" stroke="#292e42" stroke-width="1"/>`+"\n", cx-180, barY)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" text-anchor="end">-200 μK (COLD)</text>`+"\n", cx-192, barY+8)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="11" text-anchor="middle">T₀ = 2.7255 K</text>`+"\n", cx, barY+24)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#e0af68" font-size="11">+200 μK (HOT)</text>`+"\n", cx+192, barY+8)

	lx, lw, ly := 115.0, 400.0, startY-15
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7dcfff" font-size="11" letter-spacing="3">ESA PLANCK MISSION // ΛCDM MODEL</text>`+"\n", lx, ly)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="25" font-weight="bold" letter-spacing="1.5">RELIC RADIATION</text>`+"\n", lx, ly+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="13" letter-spacing="1.5">LAST SCATTERING SURFACE // z = 1090</text>`+"\n", lx, ly+54)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, ly+70, lx+lw, ly+70)

	leftMetrics := [][2]string{
		{"UNIVERSE AGE (t₀)", "13.787 ± 0.020 Gyr"},
		{"RECOMBINATION EPOCH", "379,000 YR AFTER BIG BANG"},
		{"HUBBLE CONSTANT (H₀)", "67.36 ± 0.54 km/s/Mpc"},
		{"DARK ENERGY (Ω_Λ)", "68.47 %  (ACCELERATION)"},
		{"COLD DARK MATTER (Ω_c)", "26.45 %  (HALO STRUCTURE)"},
		{"BARYONIC MATTER (Ω_b)", "4.93 %   (ORDINARY ATOMS)"},
		{"CURVATURE (Ω_k)", "0.0007 ± 0.0019 (FLAT)"},
		{"SPECTRAL INDEX (n_s)", "0.9649 ± 0.0042"},
	}
	curY := ly + 102
	for _, m := range leftMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1">%s</text>`+"\n", lx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="0.8">%s</text>`+"\n", lx+lw, curY, m[1])
		curY += 30
	}

	profY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", lx, profY-16, lx+lw, profY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#7aa2f7" font-size="11" letter-spacing="2">ANGULAR POWER SPECTRUM D_ℓ (μK²)</text>`+"\n", lx, profY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", lx, profY+18, lw)

	var specPath string
	for i := 0; i <= 160; i++ {
		k := float64(i) / 160.0
		px := lx + k*lw
		sw := 16.0 * math.Exp(-k*4.0)
		p1 := 86.0 * math.Exp(-math.Pow((k-0.26)/0.08, 2))
		p2 := 42.0 * math.Exp(-math.Pow((k-0.52)/0.07, 2))
		p3 := 34.0 * math.Exp(-math.Pow((k-0.76)/0.07, 2))
		py := (profY + 120) - (sw + p1 + p2 + p3)
		if i == 0 {
			specPath = fmt.Sprintf("M %.1f %.1f", px, py)
		} else {
			specPath += fmt.Sprintf(" L %.1f %.1f", px, py)
		}
	}
	fmt.Fprintf(f, `    <path d="%s" fill="none" stroke="#7dcfff" stroke-width="1.6"/>`+"\n", specPath)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">1ST ACOUSTIC PEAK: ℓ ≈ 220 (θ ≈ 0.82°)</text>`+"\n", lx, profY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", lx+lw+12, ly+32, bx0-20, ly+32, bx0, ly+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#7dcfff"/>`+"\n", bx0, ly+60)

	rx, rw, ry := endX+115.0, 400.0, startY-15
	statusText := fmt.Sprintf("SKY SURVEY SCAN: %03.0f%%", e*100)
	statusCol := "#e0af68"
	if p >= 0.99 {
		statusText = "ALL-SKY MAP: CALIBRATED // L2"
		statusCol = "#9ece6a"
	}

	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="3">PLANCK SPACE OBSERVATORY // L2</text>`+"\n", rx, ry)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#c0caf5" font-size="25" font-weight="bold" letter-spacing="1.5">T₀ = 2.7255 K</text>`+"\n", rx, ry+32)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="%s" font-size="13" letter-spacing="1.5">%s</text>`+"\n", rx, ry+54, statusCol, statusText)
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, ry+70, rx+rw, ry+70)

	rightMetrics := [][2]string{
		{"ORBITAL STATION", "SUN-EARTH L2 (1.5M km)"},
		{"BOLOMETER TEMP", "0.10 K (100 mK CRYOSTAT)"},
		{"FREQUENCY BANDS", "30 GHz – 857 GHz (9 CH)"},
		{"PEAK WAVELENGTH", "1.063 mm (160.23 GHz)"},
		{"PHOTON DENSITY", "411 PHOTONS / cm³"},
		{"CMB DIPOLE VELOCITY", "369.82 ± 0.11 km/s"},
		{"RMS ANISOTROPY", "ΔT / T ≈ 1.8 × 10⁻⁵"},
		{"ANGULAR RESOLUTION", "5.0 ARCMIN @ 217 GHz"},
	}
	curY = ry + 102
	for _, m := range rightMetrics {
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="12" letter-spacing="1">%s</text>`+"\n", rx, curY, m[0])
		fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#a9b1d6" font-size="12" text-anchor="end" letter-spacing="0.8">%s</text>`+"\n", rx+rw, curY, m[1])
		curY += 30
	}

	specY := curY + 28
	fmt.Fprintf(f, `    <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#292e42" stroke-width="1.2"/>`+"\n", rx, specY-16, rx+rw, specY-16)
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#bb9af7" font-size="11" letter-spacing="2">BLACKBODY SPECTRUM (COBE / FIRAS)</text>`+"\n", rx, specY+6)
	fmt.Fprintf(f, `    <rect x="%.0f" y="%.0f" width="%.0f" height="110" fill="#090a0f" stroke="#292e42" stroke-width="1"/>`+"\n", rx, specY+18, rw)

	bars := 36
	barW := (rw - 24) / float64(bars)
	for b := 0; b < bars; b++ {
		k := float64(b) / float64(bars-1)
		x := 0.4 + k*9.5
		planck := (x * x * x) / (math.Exp(x) - 1.0)
		bh := (planck / 1.42) * 86.0
		bx := rx + 12 + float64(b)*barW
		by := (specY + 120) - bh
		col := "#292e42"
		op := 0.30
		if k <= e {
			op = 0.88
			if bh > 72 {
				col = "#e0af68"
			} else if bh > 45 {
				col = "#7dcfff"
			} else {
				col = "#7aa2f7"
			}
		}
		fmt.Fprintf(f, `    <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" fill-opacity="%.2f"/>`+"\n",
			bx, by, barW*0.68, bh, col, op)
	}
	fmt.Fprintf(f, `    <text x="%.0f" y="%.0f" fill="#565f89" font-size="10" letter-spacing="1.5">DEVIATION FROM BLACKBODY: &lt; 50 ppm</text>`+"\n", rx, specY+146)
	fmt.Fprintf(f, `    <polyline points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="none" stroke="#414868" stroke-width="1" stroke-dasharray="3,3"/>`+"\n", rx-12, ry+32, bx1+20, ry+32, bx1, ry+60)
	fmt.Fprintf(f, `    <circle cx="%.0f" cy="%.0f" r="2.5" fill="#bb9af7"/>`+"\n", bx1, ry+60)
	fmt.Fprintln(f, "  </g>\n</svg>")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "anim" {
		os.RemoveAll("/tmp/cmb_frames")
		os.MkdirAll("/tmp/cmb_frames", 0755)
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
				mapFile := fmt.Sprintf("/tmp/cmb_frames/map_%03d.png", idx)
				svgFile := fmt.Sprintf("/tmp/cmb_frames/f_%03d.svg", idx)
				renderCMBMap(mapFile, easeOutCubic(p))
				renderSVG(svgFile, mapFile, p)
			}(i)
		}
		wg.Wait()
		return
	}
	renderCMBMap("/tmp/cmb_map_final.png", 1.0)
	renderSVG("/tmp/cmb_final.svg", "/tmp/cmb_map_final.png", 1.0)
}
