package pdfengine

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
)

const FontAutoLabel = "系统默认"

type FontOption struct {
	Label string
	Path  string
	Index int // TTC 索引
}

var (
	fontsOnce      sync.Once
	availableFonts []FontOption
	parsedFontMap  sync.Map // path#index -> *opentype.Font
)

// AvailableFonts 跨平台自动扫描本机已安装的常用中文字体（macOS / Windows / Linux），首项为「系统默认」。
func AvailableFonts() []FontOption {
	fontsOnce.Do(func() {
		home, _ := os.UserHomeDir()
		var probes []FontOption

		switch runtime.GOOS {
		case "darwin":
			if home != "" {
				probes = append(probes,
					FontOption{Label: "MiSans", Path: filepath.Join(home, "Library/Fonts/MiSans-Medium.ttf")},
					FontOption{Label: "MiSans", Path: filepath.Join(home, "Library/Fonts/MiSans-Regular.ttf")},
					FontOption{Label: "思源黑体", Path: filepath.Join(home, "Library/Fonts/SourceHanSansCN-Medium.otf")},
					FontOption{Label: "思源黑体", Path: filepath.Join(home, "Library/Fonts/SourceHanSansCN-Regular.otf")},
					FontOption{Label: "思源宋体", Path: filepath.Join(home, "Library/Fonts/SourceHanSerifCN-Medium.otf")},
				)
			}
			probes = append(probes,
				FontOption{Label: "苹方", Path: "/System/Library/Fonts/PingFang.ttc", Index: 0},
				FontOption{Label: "华文黑体", Path: "/System/Library/Fonts/STHeiti Medium.ttc", Index: 0},
				FontOption{Label: "冬青黑体", Path: "/System/Library/Fonts/Hiragino Sans GB.ttc", Index: 0},
				FontOption{Label: "华文宋体", Path: "/System/Library/Fonts/Supplemental/Songti.ttc", Index: 0},
				FontOption{Label: "华文楷体", Path: "/System/Library/Fonts/Supplemental/Kaiti.ttc", Index: 0},
				FontOption{Label: "华文仿宋", Path: "/System/Library/Fonts/Supplemental/STFangsong.ttf", Index: 0},
				FontOption{Label: "兰亭黑", Path: "/System/Library/Fonts/Supplemental/Lantinghei.ttc", Index: 0},
				FontOption{Label: "圆体", Path: "/System/Library/Fonts/Supplemental/Yuanti.ttc", Index: 0},
				FontOption{Label: "Arial Unicode", Path: "/System/Library/Fonts/Supplemental/Arial Unicode.ttf", Index: 0},
			)
		case "windows":
			winFonts := filepath.Join(os.Getenv("WINDIR"), "Fonts")
			if winFonts == "Fonts" {
				winFonts = `C:\Windows\Fonts`
			}
			probes = append(probes,
				FontOption{Label: "微软雅黑", Path: filepath.Join(winFonts, "msyh.ttc"), Index: 0},
				FontOption{Label: "黑体", Path: filepath.Join(winFonts, "simhei.ttf"), Index: 0},
				FontOption{Label: "宋体", Path: filepath.Join(winFonts, "simsun.ttc"), Index: 0},
				FontOption{Label: "楷体", Path: filepath.Join(winFonts, "simkai.ttf"), Index: 0},
				FontOption{Label: "仿宋", Path: filepath.Join(winFonts, "simfang.ttf"), Index: 0},
				FontOption{Label: "等线", Path: filepath.Join(winFonts, "Deng.ttf"), Index: 0},
			)
		default: // linux / 信创
			probes = append(probes,
				FontOption{Label: "思源黑体", Path: "/usr/share/fonts/opentype/noto/NotoSansCJK-Medium.ttc", Index: 0},
				FontOption{Label: "思源黑体", Path: "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", Index: 0},
				FontOption{Label: "思源黑体", Path: "/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc", Index: 0},
				FontOption{Label: "思源宋体", Path: "/usr/share/fonts/opentype/noto/NotoSerifCJK-Regular.ttc", Index: 0},
				FontOption{Label: "文泉驿正黑", Path: "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc", Index: 0},
				FontOption{Label: "文泉驿正黑", Path: "/usr/share/fonts/wqy-zenhei/wqy-zenhei.ttc", Index: 0},
				FontOption{Label: "文泉驿微米黑", Path: "/usr/share/fonts/truetype/wqy/wqy-microhei.ttc", Index: 0},
				FontOption{Label: "Droid Sans", Path: "/usr/share/fonts/truetype/droid/DroidSansFallbackFull.ttf", Index: 0},
				FontOption{Label: "DejaVu Sans", Path: "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", Index: 0},
			)
		}

		// 验证真实存在且可被 opentype 解析，按 Label 去重
		seen := make(map[string]struct{})
		var found []FontOption
		for _, p := range probes {
			if _, dup := seen[p.Label]; dup {
				continue
			}
			if _, err := os.Stat(p.Path); err != nil {
				continue
			}
			if parseOpenType(p.Path, p.Index) == nil {
				continue
			}
			seen[p.Label] = struct{}{}
			found = append(found, p)
		}

		availableFonts = make([]FontOption, 0, len(found)+1)
		if len(found) > 0 {
			availableFonts = append(availableFonts, FontOption{
				Label: FontAutoLabel,
				Path:  found[0].Path,
				Index: found[0].Index,
			})
			availableFonts = append(availableFonts, found...)
		} else {
			availableFonts = append(availableFonts, FontOption{Label: FontAutoLabel})
		}
	})
	return availableFonts
}

// AvailableFontLabels 返回用于界面下拉框显示的字体名列表。
func AvailableFontLabels() []string {
	opts := AvailableFonts()
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = o.Label
	}
	return labels
}

func parseOpenType(path string, index int) *opentype.Font {
	if path == "" {
		return nil
	}
	if cached, ok := parsedFontMap.Load(path); ok {
		if f, ok := cached.(*opentype.Font); ok {
			return f
		}
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 64 {
		parsedFontMap.Store(path, (*opentype.Font)(nil))
		return nil
	}
	if f, err := opentype.Parse(data); err == nil {
		parsedFontMap.Store(path, f)
		return f
	}
	if col, err := opentype.ParseCollection(data); err == nil && col.NumFonts() > 0 {
		idx := index
		if idx < 0 || idx >= col.NumFonts() {
			idx = 0
		}
		if f, err := col.Font(idx); err == nil {
			parsedFontMap.Store(path, f)
			return f
		}
	}
	parsedFontMap.Store(path, (*opentype.Font)(nil))
	return nil
}

func resolveFontByName(name string) *opentype.Font {
	opts := AvailableFonts()
	target := strings.TrimSpace(name)
	if target != "" && target != FontAutoLabel {
		for _, o := range opts {
			if o.Label == target {
				if f := parseOpenType(o.Path, o.Index); f != nil {
					return f
				}
			}
		}
	}
	for _, o := range opts {
		if f := parseOpenType(o.Path, o.Index); f != nil {
			return f
		}
	}
	return nil
}

func makeFontFaceFor(fontName string, ptSize float64) font.Face {
	f := resolveFontByName(fontName)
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
