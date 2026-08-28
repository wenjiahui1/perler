// Package palette 提供拼豆色板数据与色号映射。
//
// 色号体系：MARD / COCO / 漫漫 / 盼盼 / 咪小窝 五套品牌色号，
// 以 hex 颜色值为锚点互相映射。数据来源 data/colorSystemMapping.json。
package palette

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ColorSystem 色号体系类型。
type ColorSystem string

// 支持的色号体系。
const (
	MARD     ColorSystem = "MARD"
	COCO     ColorSystem = "COCO"
	ManMan   ColorSystem = "漫漫"
	PanPan   ColorSystem = "盼盼"
	MiXiaoWo ColorSystem = "咪小窝"
)

// AllColorSystems 所有色号体系，按顺序排列。
var AllColorSystems = []ColorSystem{MARD, COCO, ManMan, PanPan, MiXiaoWo}

// ColorEntry 一个标准颜色在五套色号体系中的映射。
type ColorEntry struct {
	Hex      string // 标准 hex 颜色值（大写，含 #）
	MARD     string
	COCO     string
	ManMan   string
	PanPan   string
	MiXiaoWo string
}

// Key 返回指定色号体系下的色号。
func (e ColorEntry) Key(system ColorSystem) string {
	switch system {
	case MARD:
		return e.MARD
	case COCO:
		return e.COCO
	case ManMan:
		return e.ManMan
	case PanPan:
		return e.PanPan
	case MiXiaoWo:
		return e.MiXiaoWo
	default:
		return ""
	}
}

// Palette 色板：hex -> 颜色条目。
type Palette struct {
	entries map[string]ColorEntry
	order   []string // 保持 JSON 顺序
}

// rawEntry 对应 JSON 中的单条记录。
type rawEntry struct {
	MARD     string `json:"MARD"`
	COCO     string `json:"COCO"`
	ManMan   string `json:"漫漫"`
	PanPan   string `json:"盼盼"`
	MiXiaoWo string `json:"咪小窝"`
}

// NewFromJSON 从 JSON 数据加载色板。
// JSON 结构：{"#FAF4C8": {"MARD":"A01","COCO":"E02","漫漫":"E2","盼盼":"65","咪小窝":"77"}, ...}
// 使用流式解析保持 JSON 键顺序（map 遍历无序，会导致色板顺序不稳定）。
func NewFromJSON(data []byte) (*Palette, error) {
	dec := json.NewDecoder(bytes.NewReader(data))

	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("parse json: expected object")
	}

	p := &Palette{
		entries: make(map[string]ColorEntry),
		order:   make([]string, 0),
	}

	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("parse json key: %w", err)
		}
		hexRaw, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("parse json: non-string key")
		}
		var re rawEntry
		if err := dec.Decode(&re); err != nil {
			return nil, fmt.Errorf("parse json value for %s: %w", hexRaw, err)
		}

		hex := strings.ToUpper(strings.TrimSpace(hexRaw))
		if !strings.HasPrefix(hex, "#") {
			hex = "#" + hex
		}
		if _, dup := p.entries[hex]; dup {
			continue // 重复 hex 保留首个
		}
		entry := ColorEntry{
			Hex:      hex,
			MARD:     strings.TrimSpace(re.MARD),
			COCO:     strings.TrimSpace(re.COCO),
			ManMan:   strings.TrimSpace(re.ManMan),
			PanPan:   strings.TrimSpace(re.PanPan),
			MiXiaoWo: strings.TrimSpace(re.MiXiaoWo),
		}
		p.entries[hex] = entry
		p.order = append(p.order, hex)
	}

	if len(p.entries) == 0 {
		return nil, fmt.Errorf("json contains no colors")
	}
	return p, nil
}

// LoadFromFile 从 JSON 文件加载色板。
func LoadFromFile(path string) (*Palette, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return NewFromJSON(data)
}

// Entry 返回指定 hex 对应的颜色条目。
func (p *Palette) Entry(hex string) (ColorEntry, bool) {
	e, ok := p.entries[strings.ToUpper(hex)]
	return e, ok
}

// ByMARD 返回指定 MARD 色号对应的颜色条目。
func (p *Palette) ByMARD(mard string) (ColorEntry, bool) {
	for _, e := range p.entries {
		if e.MARD == mard {
			return e, true
		}
	}
	return ColorEntry{}, false
}

// All 返回所有颜色条目（按 JSON 顺序）。
func (p *Palette) All() []ColorEntry {
	out := make([]ColorEntry, 0, len(p.order))
	for _, k := range p.order {
		out = append(out, p.entries[k])
	}
	return out
}

// Len 返回颜色数量。
func (p *Palette) Len() int {
	return len(p.entries)
}
