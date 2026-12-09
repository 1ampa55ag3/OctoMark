package pdfengine

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type DistributionMode int

const (
	ModeSingle DistributionMode = 0
	ModeBatch  DistributionMode = 1
)

type ColorChoice string

const (
	ColorAdaptive ColorChoice = "adaptive"
	ColorGray     ColorChoice = "gray"
	ColorWhite    ColorChoice = "white"
	ColorBlue     ColorChoice = "blue"
	ColorRed      ColorChoice = "red"
	ColorCustom   ColorChoice = "custom"
)

type DensityPreset int

const (
	DensitySparse DensityPreset = 0
	DensityMedium DensityPreset = 1
	DensityDense  DensityPreset = 2
)

type QualityPreset int

const (
	QualityBalanced QualityPreset = 0
	QualityHigh     QualityPreset = 1
	QualityUltra    QualityPreset = 2
)

func (q QualityPreset) TargetMaxPx() float64 {
	switch q {
	case QualityBalanced:
		return 2200
	case QualityUltra:
		return 4400
	default:
		return 3400
	}
}

func (q QualityPreset) JPEGQuality() int {
	switch q {
	case QualityBalanced:
		return 83
	case QualityUltra:
		return 93
	default:
		return 88
	}
}

type WatermarkConfig struct {
	PrimaryText          string
	IncludeDate          bool
	IncludeSecondary     bool
	SecondaryText        string
	IncludeTrackingCode  bool
	GenerateAuditCSV     bool
	PerRecipientPassword bool

	ColorChoice  ColorChoice
	CustomColor  color.RGBA
	FontName     string
	Opacity      float64 // 0.04 .. 0.45
	FontSize     float64 // 14 .. 48 pt
	AngleDegrees float64 // -45 .. 45
	Density      DensityPreset

	FlattenAntiRemoval bool
	Quality            QualityPreset
	LockPermissions    bool
	AllowsPrinting     bool
	OpenPassword       string
}

func DefaultConfig() WatermarkConfig {
	return WatermarkConfig{
		PrimaryText:         "内部资料 严禁外传",
		IncludeDate:         false,
		IncludeSecondary:    false,
		SecondaryText:       "",
		IncludeTrackingCode: true,
		GenerateAuditCSV:    true,
		PerRecipientPassword: false,
		ColorChoice:         ColorAdaptive,
		CustomColor:         color.RGBA{R: 28, G: 79, B: 163, A: 255},
		FontName:            FontAutoLabel,
		Opacity:             0.14,
		FontSize:            24,
		AngleDegrees:        20,
		Density:             DensityMedium,
		FlattenAntiRemoval:  true,
		Quality:             QualityHigh,
		LockPermissions:     true,
		AllowsPrinting:      true,
		OpenPassword:        "",
	}
}

func (c WatermarkConfig) ResolvedLines(recipient, trackingCode string) []string {
	base := strings.TrimSpace(c.PrimaryText)
	r := strings.TrimSpace(recipient)

	var primary string
	if r != "" {
		switch {
		case strings.Contains(base, "{对象}"):
			primary = strings.ReplaceAll(base, "{对象}", r)
		case strings.Contains(base, "{name}"):
			primary = strings.ReplaceAll(base, "{name}", r)
		case base == "":
			primary = r
		default:
			primary = base + " · " + r
		}
	} else {
		primary = strings.ReplaceAll(strings.ReplaceAll(base, "{对象}", "内部专阅"), "{name}", "内部专阅")
	}

	var lines []string
	if primary != "" {
		runes := []rune(primary)
		if len(runes) > 120 {
			primary = string(runes[:120])
		}
		lines = append(lines, primary)
	}

	var extras []string
	if trackingCode != "" && c.IncludeTrackingCode {
		extras = append(extras, trackingCode)
	}
	if c.IncludeSecondary {
		sub := strings.TrimSpace(c.SecondaryText)
		if sub != "" {
			extras = append(extras, sub)
		}
	}
	if c.IncludeDate {
		extras = append(extras, time.Now().Format("2006.01.02"))
	}
	if len(extras) > 0 {
		lines = append(lines, strings.Join(extras, " · "))
	}
	if len(lines) == 0 {
		return []string{"内部专阅"}
	}
	return lines
}

type BatchRecipient struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

type PresetGroup struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Names []string `json:"names"`
}

type ExportProgress struct {
	Completed int
	Total     int
	Message   string
}

func (p ExportProgress) Fraction() float64 {
	if p.Total <= 0 {
		return 0
	}
	v := float64(p.Completed) / float64(p.Total)
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

type ExportResult struct {
	OutputPaths []string
	AuditCSV    string
	Elapsed     time.Duration
	TotalBytes  int64
}

func FormatBytes(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

var leadingIdxRE = regexp.MustCompile(`^(?:[(（]?\d{1,3}[)）]?[.、)\s]+|[①②③④⑤⑥⑦⑧⑨⑩]\s*)`)

// ParseRecipients 智能解析 Excel 制表符多列、微信接龙去序号、顿号/逗号/分号与换行并保序去重。
func ParseRecipients(raw string) []string {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var tokens []string

	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.Contains(t, "\t") {
			parts := strings.Split(t, "\t")
			var cols []string
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					cols = append(cols, p)
				}
			}
			if len(cols) > 0 {
				tokens = append(tokens, strings.Join(cols, " "))
			}
			continue
		}
		pieces := strings.FieldsFunc(t, func(r rune) bool {
			return r == '、' || r == ',' || r == '，' || r == ';' || r == '；'
		})
		tokens = append(tokens, pieces...)
	}

	seen := make(map[string]struct{}, len(tokens))
	var out []string
	for _, tok := range tokens {
		s := strings.TrimSpace(leadingIdxRE.ReplaceAllString(strings.TrimSpace(tok), ""))
		if s == "" {
			continue
		}
		if _, dup := seen[s]; !dup {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

func presetStorePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "OctoMarkGo", "presets.json")
}

func LoadPresetGroups() []PresetGroup {
	data, err := os.ReadFile(presetStorePath())
	if err != nil {
		return nil
	}
	var groups []PresetGroup
	if err := json.Unmarshal(data, &groups); err != nil {
		return nil
	}
	return groups
}

func SavePresetGroups(groups []PresetGroup) {
	p := presetStorePath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	data, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(p, data, 0o644)
}
