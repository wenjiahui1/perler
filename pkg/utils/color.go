// Package utils 提供通用工具：颜色转换、图片解码、点阵字体绘制等。
// 本包不依赖项目业务包，可被 internal 与 cmd 复用。
package utils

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

// DistanceSq 返回平方欧氏距离（避免开方，用于比较与最近色查找）。
func (rgb RGB) DistanceSq(other RGB) float64 {
	dr := float64(rgb.R) - float64(other.R)
	dg := float64(rgb.G) - float64(other.G)
	db := float64(rgb.B) - float64(other.B)
	return dr*dr + dg*dg + db*db
}

// Distance 返回欧氏距离（与参考项目 colorDistance 语义一致）。
func (rgb RGB) Distance(other RGB) float64 {
	return math.Sqrt(rgb.DistanceSq(other))
}
