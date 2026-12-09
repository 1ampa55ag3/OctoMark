package pdfengine

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
)

var (
	fontOnce   sync.Once
	parsedFont *opentype.Font
)

// loadCJKFont 跨平台自动加载系统内置中文无衬线黑体（纯 Go 零 cgo，支持 TTF / OTF / TTC）。
func loadCJKFont() *opentype.Font {
	fontOnce.Do(func() {
		var candidates []string
		home, _ := os.UserHomeDir()
		switch runtime.GOOS {
		case "darwin":
			if home != "" {
				candidates = append(candidates,
					filepath.Join(home, "Library/Fonts/MiSans-Medium.ttf"),
					filepath.Join(home, "Library/Fonts/MiSans-Regular.ttf"),
					filepath.Join(home, "Library/Fonts/SourceHanSansCN-Medium.otf"),
				)
			}
			candidates = append(candidates,
				"/System/Library/Fonts/STHeiti Medium.ttc",
				"/System/Library/Fonts/Hiragino Sans GB.ttc",
				"/System/Library/Fonts/PingFang.ttc",
				"/System/Library/Fonts/Supplemental/Arial Unicode.ttf",
			)
		case "windows":
			winFonts := filepath.Join(os.Getenv("WINDIR"), "Fonts")
			if winFonts == "Fonts" {
				winFonts = `C:\Windows\Fonts`
			}
			candidates = append(candidates,
				filepath.Join(winFonts, "msyh.ttc"),
				filepath.Join(winFonts, "msyhbd.ttc"),
				filepath.Join(winFonts, "simhei.ttf"),
				filepath.Join(winFonts, "simsun.ttc"),
			)
		default: // linux / 信创
			candidates = append(candidates,
				"/usr/share/fonts/opentype/noto/NotoSansCJK-Medium.ttc",
				"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
				"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
				"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
				"/usr/share/fonts/wqy-zenhei/wqy-zenhei.ttc",
				"/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf",
				"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			)
		}

		for _, path := range candidates {
			data, err := os.ReadFile(path)
			if err != nil || len(data) < 64 {
				continue
			}
			if f, err := opentype.Parse(data); err == nil {
				parsedFont = f
				return
			}
			if col, err := opentype.ParseCollection(data); err == nil && col.NumFonts() > 0 {
				if f, err := col.Font(0); err == nil {
					parsedFont = f
					return
				}
			}
		}
	})
	return parsedFont
}

func makeFontFace(ptSize float64) font.Face {
	f := loadCJKFont()
	if f == nil {
		return basicfont.Face7x13
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    ptSize,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return basicfont.Face7x13
	}
	return face
}

func resolveWatermarkColors(cfg WatermarkConfig) (mainC color.NRGBA, shadowC color.NRGBA, hasShadow bool) {
	op := math.Round(cfg.Opacity*100) / 100
	if op < 0.03 {
		op = 0.03
	}
	if op > 0.65 {
		op = 0.65
	}
	a := uint8(math.Round(op * 255))

	switch cfg.ColorChoice {
	case ColorAdaptive:
		sa := uint8(math.Round(op * 0.92 * 255))
		return color.NRGBA{R: 255, G: 255, B: 255, A: a}, color.NRGBA{R: 12, G: 28, B: 64, A: sa}, true
	case ColorWhite:
		return color.NRGBA{R: 255, G: 255, B: 255, A: a}, color.NRGBA{}, false
	case ColorGray:
		return color.NRGBA{R: 51, G: 64, B: 87, A: a}, color.NRGBA{}, false
	case ColorBlue:
		return color.NRGBA{R: 28, G: 79, B: 163, A: a}, color.NRGBA{}, false
	case ColorRed:
		return color.NRGBA{R: 194, G: 41, B: 46, A: a}, color.NRGBA{}, false
	case ColorCustom:
		return color.NRGBA{R: cfg.CustomColor.R, G: cfg.CustomColor.G, B: cfg.CustomColor.B, A: a}, color.NRGBA{}, false
	default:
		sa := uint8(math.Round(op * 0.92 * 255))
		return color.NRGBA{R: 255, G: 255, B: 255, A: a}, color.NRGBA{R: 12, G: 28, B: 64, A: sa}, true
	}
}

// RenderWatermarkTile 预渲染单组水平水印块（再经抗锯齿仿射旋转砖墙平铺，单页合成极快）。
func renderWatermarkTile(lines []string, pxFontSize float64, mainC, shadowC color.NRGBA, hasShadow bool) *image.RGBA {
	primaryFace := makeFontFace(pxFontSize)
	defer primaryFace.Close()
	subSize := math.Max(pxFontSize*0.72, 9)
	secondaryFace := makeFontFace(subSize)
	defer secondaryFace.Close()

	type lineMetric struct {
		text   string
		face   font.Face
		width  int
		ascent int
		height int
	}
	metrics := make([]lineMetric, 0, len(lines))
	maxW := 0
	totalH := 0
	for i, text := range lines {
		face := primaryFace
		if i > 0 {
			face = secondaryFace
		}
		m := face.Metrics()
		adv := font.MeasureString(face, text).Ceil()
		asc := m.Ascent.Ceil()
		desc := m.Descent.Ceil()
		h := asc + desc
		if h < int(pxFontSize) {
			h = int(pxFontSize)
		}
		if adv > maxW {
			maxW = adv
		}
		if i > 0 {
			totalH += int(math.Round(subSize * 0.36))
		}
		totalH += h
		metrics = append(metrics, lineMetric{text: text, face: face, width: adv, ascent: asc, height: h})
	}

	pad := int(math.Max(math.Round(pxFontSize*0.35), 8))
	tileW := maxW + pad*2
	tileH := totalH + pad*2
	if tileW < 4 {
		tileW = 4
	}
	if tileH < 4 {
		tileH = 4
	}

	tile := image.NewRGBA(image.Rect(0, 0, tileW, tileH))
	shadowOff := int(math.Max(math.Round(pxFontSize*0.05), 1))

	curY := pad
	for i, lm := range metrics {
		if i > 0 {
			curY += int(math.Round(subSize * 0.36))
		}
		x := (tileW - lm.width) / 2
		baselineY := curY + lm.ascent

		if hasShadow {
			d := &font.Drawer{
				Dst:  tile,
				Src:  image.NewUniform(shadowC),
				Face: lm.face,
				Dot:  fixed.P(x+shadowOff, baselineY+shadowOff),
			}
			d.DrawString(lm.text)
		}

		d := &font.Drawer{
			Dst:  tile,
			Src:  image.NewUniform(mainC),
			Face: lm.face,
			Dot:  fixed.P(x, baselineY),
		}
		d.DrawString(lm.text)
		curY += lm.height
	}
	return tile
}

// ApplyWatermark 将斜向多行砖墙水印像素级烧录进目标页面图像（返回新图像，不污染缓存底图）。
func ApplyWatermark(base *image.RGBA, logicalW, logicalH float64, cfg WatermarkConfig, recipient, trackingCode string) *image.RGBA {
	if base == nil {
		return nil
	}
	b := base.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(out.Pix, base.Pix)

	if w <= 1 || h <= 1 || logicalW <= 1 || logicalH <= 1 {
		return out
	}

	lines := cfg.ResolvedLines(recipient, trackingCode)
	scale := float64(w) / logicalW
	pxFontSize := math.Max(math.Min(math.Round(cfg.FontSize), 96), 10) * scale

	mainC, shadowC, hasShadow := resolveWatermarkColors(cfg)
	tile := renderWatermarkTile(lines, pxFontSize, mainC, shadowC, hasShadow)
	tb := tile.Bounds()
	tw, th := float64(tb.Dx()), float64(tb.Dy())

	var colMul, rowMul float64
	switch cfg.Density {
	case DensitySparse:
		colMul, rowMul = 1.65, 6.2
	case DensityDense:
		colMul, rowMul = 1.12, 3.6
	default:
		colMul, rowMul = 1.35, 4.8
	}

	colStep := math.Max(tw*colMul, pxFontSize*9.0)
	extraH := 0.0
	if len(lines) > 1 {
		extraH = pxFontSize * 1.15
	}
	rowStep := math.Max(pxFontSize*rowMul+extraH, pxFontSize*3.6)

	// 坐标系：标准屏幕 Y 向下，正角度（如 +20°）在视觉上左下→右上需对应 -radians
	rad := -math.Round(cfg.AngleDegrees) * math.Pi / 180.0
	cosA, sinA := math.Cos(rad), math.Sin(rad)

	// 预先将单个水印块旋转一次，后续砖墙平铺直接 Over 合成（性能再提 6 倍！）
	rotW := int(math.Ceil(math.Abs(tw*cosA)+math.Abs(th*sinA))) + 4
	rotH := int(math.Ceil(math.Abs(tw*sinA)+math.Abs(th*cosA))) + 4
	rotTile := image.NewRGBA(image.Rect(0, 0, rotW, rotH))

	// 围绕 tile 中心旋转至 rotTile 中心
	cxSrc, cySrc := tw/2.0, th/2.0
	cxDst, cyDst := float64(rotW)/2.0, float64(rotH)/2.0
	aff := f64.Aff3{
		cosA, -sinA, cxDst - cosA*cxSrc + sinA*cySrc,
		sinA, cosA, cyDst - sinA*cxSrc - cosA*cySrc,
	}
	xdraw.BiLinear.Transform(rotTile, aff, tile, tb, xdraw.Over, nil)

	diag := math.Hypot(float64(w), float64(h))
	halfSpan := diag * 0.72
	cxPage, cyPage := float64(w)/2.0, float64(h)/2.0

	const maxIter = 200
	rowIdx := 0
	for uy := -halfSpan; uy <= halfSpan && rowIdx < maxIter; uy += rowStep {
		stagger := 0.0
		if rowIdx%2 == 1 {
			stagger = colStep * 0.5
		}
		colIdx := 0
		for ux := -halfSpan - colStep + stagger; ux <= halfSpan+colStep && colIdx < maxIter; ux += colStep {
			// 将旋转网格坐标 (ux, uy) 映射回页面坐标
			px := cxPage + ux*cosA - uy*sinA
			py := cyPage + ux*sinA + uy*cosA

			dx := int(math.Round(px)) - rotW/2
			dy := int(math.Round(py)) - rotH/2
			dstRect := image.Rect(dx, dy, dx+rotW, dy+rotH)
			if dstRect.Overlaps(out.Bounds()) {
				xdraw.Draw(out, dstRect, rotTile, image.Point{}, xdraw.Over)
			}
			colIdx++
		}
		rowIdx++
	}

	return out
}
