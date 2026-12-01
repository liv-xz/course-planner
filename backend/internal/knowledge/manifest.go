package knowledge

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var manifestGradeRe = regexp.MustCompile(`^\d{4}$`)

// Manifest 知识文档元数据清单。
type Manifest struct {
	Documents []ManifestEntry `json:"documents"`
}

// ManifestEntry 单个文档的适用范围。
type ManifestEntry struct {
	Source  string `json:"source"`
	Major   string `json:"major"`
	Grade   string `json:"grade"`
	DocType string `json:"doc_type"`
	Status  string `json:"status"`
}

// LoadManifest 读取并校验 manifest，返回 source -> entry。
func LoadManifest(path string) (map[string]ManifestEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("解析 manifest 失败: %w", err)
	}
	out := make(map[string]ManifestEntry, len(m.Documents))
	for i, e := range m.Documents {
		e.Source = strings.TrimSpace(e.Source)
		e.Major = strings.TrimSpace(e.Major)
		e.Grade = strings.TrimSpace(e.Grade)
		e.DocType = strings.TrimSpace(e.DocType)
		e.Status = strings.TrimSpace(e.Status)
		if e.Source == "" {
			return nil, fmt.Errorf("manifest 第 %d 条缺少 source", i+1)
		}
		if e.DocType == "" {
			return nil, fmt.Errorf("manifest %s 缺少 doc_type", e.Source)
		}
		if e.Status == "" {
			e.Status = "approved"
		}
		if e.Status != "approved" && e.Status != "draft" {
			return nil, fmt.Errorf("manifest %s status 不合法: %s", e.Source, e.Status)
		}
		if e.Grade != "" && !manifestGradeRe.MatchString(e.Grade) {
			return nil, fmt.Errorf("manifest %s grade 不合法: %s", e.Source, e.Grade)
		}
		if _, ok := out[e.Source]; ok {
			return nil, fmt.Errorf("manifest source 重复: %s", e.Source)
		}
		out[e.Source] = e
	}
	return out, nil
}

// Scope 生成检索范围键。
// major_id=0 且 grade 为空：global
// 只有专业：major:<id>
// 只有年级：grade:<grade>
// 专业+年级：major:<id>:grade:<grade>
func Scope(majorID int64, grade string) string {
	grade = strings.TrimSpace(grade)
	switch {
	case majorID <= 0 && grade == "":
		return "global"
	case majorID > 0 && grade == "":
		return fmt.Sprintf("major:%d", majorID)
	case majorID <= 0:
		return "grade:" + grade
	default:
		return fmt.Sprintf("major:%d:grade:%s", majorID, grade)
	}
}
