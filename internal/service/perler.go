// Package service 实现拼豆业务逻辑，供 handler 层调用。
package service

import (
	"fmt"
	"image"
	"strings"

	"perler/internal/palette"
	"perler/internal/pixelate"
	"perler/internal/render"
)

// PerlerService 拼豆业务服务。
type PerlerService struct {
	palette *palette.Palette
}

// NewPerlerService 创建业务服务。
func NewPerlerService(pal *palette.Palette) *PerlerService {
	return &PerlerService{palette: pal}
}

// Palette 返回色板（供 handler 查询）。
func (s *PerlerService) Palette() *palette.Palette {
	return s.palette
}

// PixelateParams 像素化参数。
type PixelateParams struct {
	Image        image.Image
	Granularity  int
	Threshold    int
	Mode         string
	ColorSystem  string
	PaletteHexes []string // 自定义色板过滤；空=全部
}

// PixelateResult 像素化结果。
type PixelateResult struct {
	Grid        *pixelate.Grid
	ColorCounts map[string]pixelate.ColorCount
	TotalCount  int
	Palette     []palette.PaletteColor // 本次使用的调色板
}

// Pixelate 执行完整像素化流程：初始映射 → 相似色合并 → 背景移除 → 统计。
func (s *PerlerService) Pixelate(p PixelateParams) (*PixelateResult, error) {
	if p.Image == nil {
		return nil, fmt.Errorf("image is nil")
	}

	system := palette.ColorSystem(p.ColorSystem)
	if system == "" {
		system = palette.MARD
	}
	mode := pixelate.PixelationMode(p.Mode)
	if mode != pixelate.ModeAverage {
		mode = pixelate.ModeDominant
	}
	granularity := p.Granularity
	if granularity <= 0 {
		granularity = 50
	}
	threshold := float64(p.Threshold)
	if threshold < 0 {
		threshold = 30
	}

	pal := s.buildPalette(system, p.PaletteHexes)

	// 网格尺寸：横轴 N，纵轴按宽高比
	bounds := p.Image.Bounds()
	aspect := float64(bounds.Dy()) / float64(bounds.Dx())
	n := granularity
	m := int(float64(n) * aspect)
	if m < 1 {
		m = 1
	}

	// 1. 初始颜色映射
	fallback := palette.PaletteColor{}
	if len(pal) > 0 {
		fallback = pal[0]
	}
	grid := pixelate.CalculatePixelGrid(p.Image, n, m, pal, mode, fallback)

	// 2. 相似颜色合并
	grid = pixelate.MergeSimilarColors(grid, threshold, pal)

	// 3. 背景移除
	pixelate.RemoveBackground(grid, nil)

	counts, total := pixelate.RecalculateStats(grid)
	return &PixelateResult{Grid: grid, ColorCounts: counts, TotalCount: total, Palette: pal}, nil
}

// buildPalette 构建调色板，支持自定义色板过滤。
func (s *PerlerService) buildPalette(system palette.ColorSystem, hexes []string) []palette.PaletteColor {
	pal := s.palette.BuildPalette(system)
	if len(hexes) == 0 {
		return pal
	}
	allowed := make(map[string]bool, len(hexes))
	for _, h := range hexes {
		allowed[strings.ToUpper(h)] = true
	}
	filtered := make([]palette.PaletteColor, 0, len(allowed))
	for _, pc := range pal {
		if allowed[pc.Hex] {
			filtered = append(filtered, pc)
		}
	}
	if len(filtered) > 0 {
		return filtered
	}
	return pal
}

// RemapParams 颜色排除参数。
type RemapParams struct {
	Grid              *pixelate.Grid
	InitialGridColors []string
	ExcludedColors    []string
	ExcludeHex        string
	ColorSystem       string
}

// RemapExcluded 排除颜色并重映射。返回更新后的统计。
func (s *PerlerService) RemapExcluded(p RemapParams) (map[string]pixelate.ColorCount, int, error) {
	system := palette.ColorSystem(p.ColorSystem)
	if system == "" {
		system = palette.MARD
	}
	pal := s.palette.BuildPalette(system)

	initial := make(map[string]bool, len(p.InitialGridColors))
	for _, k := range p.InitialGridColors {
		initial[k] = true
	}
	excluded := make(map[string]bool, len(p.ExcludedColors))
	for _, k := range p.ExcludedColors {
		excluded[k] = true
	}

	ok := pixelate.RemapExcludedColor(p.Grid, initial, excluded, p.ExcludeHex, pal)
	if !ok {
		return nil, 0, fmt.Errorf("cannot exclude color %s: no valid remap target", p.ExcludeHex)
	}
	counts, total := pixelate.RecalculateStats(p.Grid)
	return counts, total, nil
}

// RemoveBackground 一键去背景。返回是否移除及更新后的统计。
func (s *PerlerService) RemoveBackground(grid *pixelate.Grid, colorSystem string) (bool, map[string]pixelate.ColorCount, int) {
	removed := pixelate.AutoRemoveBackground(grid)
	counts, total := pixelate.RecalculateStats(grid)
	return removed, counts, total
}

// RenderPatternParams 图纸渲染参数。
type RenderPatternParams struct {
	Grid        *pixelate.Grid
	ColorCounts map[string]pixelate.ColorCount
	TotalCount  int
	ColorSystem string
	Options     render.DownloadOptions
}

// RenderPattern 渲染带 Key 图纸 PNG。
func (s *PerlerService) RenderPattern(p RenderPatternParams) ([]byte, error) {
	system := palette.ColorSystem(p.ColorSystem)
	if system == "" {
		system = palette.MARD
	}
	pal := s.palette.BuildPalette(system)
	opts := p.Options
	if opts.GridLineColor == "" {
		opts = render.DefaultDownloadOptions()
	}
	return render.RenderPattern(p.Grid, p.ColorCounts, p.TotalCount, system, pal, opts)
}

// RenderStats 渲染颜色统计图 PNG。
func (s *PerlerService) RenderStats(counts map[string]pixelate.ColorCount, total int, colorSystem string) ([]byte, error) {
	system := palette.ColorSystem(colorSystem)
	if system == "" {
		system = palette.MARD
	}
	pal := s.palette.BuildPalette(system)
	return render.RenderStats(counts, total, system, pal)
}
