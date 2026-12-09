package pdfengine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const maxHistoryEntries = 100

// HistoryEntry 记录一次单份或批量分发加密导出（纯本地离线存储，支持查账、定位文件与一键复用配置）。
type HistoryEntry struct {
	ID                   string           `json:"id"`
	Timestamp            time.Time        `json:"timestamp"`
	SourceName           string           `json:"source_name"`
	SourcePath           string           `json:"source_path"`
	Mode                 DistributionMode `json:"mode"`
	Recipients           []string         `json:"recipients,omitempty"`
	WatermarkPreview     string           `json:"watermark_preview"`
	OutputPaths          []string         `json:"output_paths"`
	AuditCSV             string           `json:"audit_csv,omitempty"`
	TotalBytes           int64            `json:"total_bytes"`
	ElapsedMs            int64            `json:"elapsed_ms"`
	PerRecipientPassword bool             `json:"per_recipient_password"`
	Config               WatermarkConfig  `json:"config"`
}

func historyStorePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "OctoMarkGo", "history.json")
}

func LoadHistory() []HistoryEntry {
	p := historyStorePath()
	if p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var list []HistoryEntry
	if err := json.Unmarshal(data, &list); err != nil {
		return nil
	}
	return list
}

func SaveHistory(list []HistoryEntry) {
	p := historyStorePath()
	if p == "" {
		return
	}
	if len(list) > maxHistoryEntries {
		list = list[:maxHistoryEntries]
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if data, err := json.MarshalIndent(list, "", "  "); err == nil {
		tmp := p + ".tmp"
		if os.WriteFile(tmp, data, 0o600) == nil {
			_ = os.Rename(tmp, p)
		}
	}
}

// PrimaryRevealPath 优先返回分发台账 CSV，其次返回首个导出 PDF。
func (h HistoryEntry) PrimaryRevealPath() string {
	if h.AuditCSV != "" {
		return h.AuditCSV
	}
	if len(h.OutputPaths) > 0 {
		return h.OutputPaths[0]
	}
	return ""
}
