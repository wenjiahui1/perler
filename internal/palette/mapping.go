package palette

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// RGB 颜色结构。
type RGB struct {
	R, G, B uint8
}

// HexToRGB 将 hex 颜色字符串转换为 RGB。
// 支持 "#RRGGBB" 或 "RRGGBB" 格式。
func HexToRGB(hex string) (RGB, error) {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return RGB{}, fmt.Errorf("invalid hex color: %s", hex)
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(h, "%02x%02x%02x", &r, &g, &b); err != nil {
		return RGB{}, fmt.Errorf("invalid hex color %s: %w", hex, err)
	}
	return RGB{R: r, G: g, B: b}, nil
}

// RGBToHex 将 RGB 转换为 hex 字符串（大写，含 #）。
func RGBToHex(rgb RGB) string {
	return fmt.Sprintf("#%02X%02X%02X", rgb.R, rgb.G, rgb.B)
}

// ToColor 转换为标准库 color.Color。
func (rgb RGB) ToColor() color.Color {
	return color.RGBA{R: rgb.R, G: rgb.G, B: rgb.B, A: 255}
}

// Distance 计算两个 RGB 颜色的欧氏距离（与参考项目 colorDistance 一致）。
func (rgb RGB) Distance(other RGB) float64 {
	dr := float64(rgb.R) - float64(other.R)
	dg := float64(rgb.G) - float64(other.G)
	db := float64(rgb.B) - float64(other.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

// PaletteColor 调色板中的一个颜色（含色号 key 和 hex）。
type PaletteColor struct {
	Key string `json:"key"` // 当前色号体系下的色号
	Hex string `json:"hex"` // hex 颜色值
	RGB RGB    `json:"-"`   // 内部使用，不序列化（前端无需）
}

// BuildPalette 根据色号体系构建调色板颜色列表。
// 返回按 JSON 顺序排列的 PaletteColor 列表。
func (p *Palette) BuildPalette(system ColorSystem) []PaletteColor {
	entries := p.All()
	out := make([]PaletteColor, 0, len(entries))
	for _, e := range entries {
		rgb, err := HexToRGB(e.Hex)
		if err != nil {
			continue
		}
		out = append(out, PaletteColor{
			Key: e.Key(system),
			Hex: e.Hex,
			RGB: rgb,
		})
	}
	return out
}

// FindClosest 在调色板中查找与目标 RGB 最接近的颜色。
// 返回最接近的 PaletteColor。
func FindClosest(target RGB, palette []PaletteColor) (PaletteColor, bool) {
	if len(palette) == 0 {
		return PaletteColor{}, false
	}
	best := palette[0]
	bestDist := target.Distance(best.RGB)
	for _, pc := range palette[1:] {
		d := target.Distance(pc.RGB)
		if d < bestDist {
			bestDist = d
			best = pc
		}
		if d == 0 {
			break
		}
	}
	return best, true
}

// ConvertKeyToHex 将指定色号体系的色号转换为 hex 值。
func (p *Palette) ConvertKeyToHex(key string, system ColorSystem) string {
	for _, e := range p.entries {
		if e.Key(system) == key {
			return e.Hex
		}
	}
	return key
}

// GetColorKeyByHex 返回指定 hex 在指定色号体系下的色号。
// 找不到时返回 "?"。
func (p *Palette) GetColorKeyByHex(hex string, system ColorSystem) string {
	e, ok := p.Entry(hex)
	if !ok {
		return "?"
	}
	key := e.Key(system)
	if key == "" {
		return "?"
	}
	return key
}
