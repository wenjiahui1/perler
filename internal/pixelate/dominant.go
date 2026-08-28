// Package pixelate 实现拼豆像素化核心算法。
//
// 与参考项目 perler-beads-ai 行为一致：
//  1. 初始颜色映射（max pooling / mean pooling）
//  2. 区域颜色合并（BFS）
//  3. 背景移除（洪水填充）
//  4. 颜色排除与重映射
package pixelate

import (
	"image"
	"image/color"

	"perler/internal/palette"
)

// PixelationMode 像素化模式。
type PixelationMode string

const (
	// ModeDominant 卡通模式（主色，max pooling）。
	ModeDominant PixelationMode = "dominant"
	// ModeAverage 真实模式（平均色，mean pooling）。
	ModeAverage PixelationMode = "average"
)

// TransparentKey 透明/外部单元格的 key。
const TransparentKey = "ERASE"

// MappedPixel 网格中的一个单元格。
type MappedPixel struct {
	Key        string `json:"key"`        // 色号 key（hex 或色号）
	Color      string `json:"color"`      // hex 颜色值
	IsExternal bool   `json:"isExternal"` // 是否为外部背景
}

// TransparentPixel 透明单元格数据。
var TransparentPixel = MappedPixel{
	Key:        TransparentKey,
	Color:      "#FFFFFF",
	IsExternal: true,
}

// Grid 像素化网格数据。
type Grid struct {
	Data [][]MappedPixel
	N    int // 列数
	M    int // 行数
}

// NewGrid 创建空网格，用 fallback 颜色填充。
func NewGrid(n, m int, fallback MappedPixel) *Grid {
	data := make([][]MappedPixel, m)
	for j := range data {
		data[j] = make([]MappedPixel, n)
		for i := range data[j] {
			data[j][i] = fallback
		}
	}
	return &Grid{Data: data, N: n, M: m}
}

// calculateCellRepresentativeColor 计算图像指定区域的代表色。
// 忽略 alpha < 128 的透明像素。
// mode=dominant 时取像素频率最高的 RGB（max pooling）；
// mode=average 时取平均 RGB（mean pooling）。
// 区域无有效像素时返回 nil。
func calculateCellRepresentativeColor(img *image.RGBA, startX, startY, width, height int, mode PixelationMode) *palette.RGB {
	var rSum, gSum, bSum int
	pixelCount := 0
	colorCounts := make(map[palette.RGB]int)
	var dominant *palette.RGB
	maxCount := 0

	endX := startX + width
	endY := startY + height
	if endX > img.Bounds().Max.X {
		endX = img.Bounds().Max.X
	}
	if endY > img.Bounds().Max.Y {
		endY = img.Bounds().Max.Y
	}

	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			c := img.RGBAAt(x, y)
			if c.A < 128 {
				continue
			}
			rgb := palette.RGB{R: c.R, G: c.G, B: c.B}
			pixelCount++
			if mode == ModeAverage {
				rSum += int(c.R)
				gSum += int(c.G)
				bSum += int(c.B)
			} else {
				colorCounts[rgb]++
				if colorCounts[rgb] > maxCount {
					maxCount = colorCounts[rgb]
					r := rgb
					dominant = &r
				}
			}
		}
	}

	if pixelCount == 0 {
		return nil
	}
	if mode == ModeAverage {
		return &palette.RGB{
			R: uint8(rSum / pixelCount),
			G: uint8(gSum / pixelCount),
			B: uint8(bSum / pixelCount),
		}
	}
	return dominant
}

// CalculatePixelGrid 根据原始图像、网格尺寸、调色板和模式计算像素化网格。
// 与参考项目 calculatePixelGrid 行为一致。
func CalculatePixelGrid(img image.Image, n, m int, pal []palette.PaletteColor, mode PixelationMode, fallback palette.PaletteColor) *Grid {
	bounds := img.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	// 转换为 RGBA 以便读取像素
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}

	fallbackPixel := MappedPixel{Key: fallback.Key, Color: fallback.Hex}
	grid := NewGrid(n, m, fallbackPixel)

	cellWidth := float64(imgWidth) / float64(n)
	cellHeight := float64(imgHeight) / float64(m)

	for j := 0; j < m; j++ {
		for i := 0; i < n; i++ {
			startX := int(float64(i) * cellWidth)
			startY := int(float64(j) * cellHeight)
			endX := min(imgWidth, int(float64(i+1)*cellWidth+0.999))
			endY := min(imgHeight, int(float64(j+1)*cellHeight+0.999))
			curW := max(1, endX-startX)
			curH := max(1, endY-startY)

			rep := calculateCellRepresentativeColor(rgba, startX, startY, curW, curH, mode)
			if rep != nil {
				if closest, ok := palette.FindClosest(*rep, pal); ok {
					grid.Data[j][i] = MappedPixel{Key: closest.Key, Color: closest.Hex}
				}
			} else {
				grid.Data[j][i] = TransparentPixel
			}
		}
	}
	return grid
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

var _ = color.RGBA{}
