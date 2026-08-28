package pixelate

import (
	"perler/internal/palette"
)

// RemapExcludedColor 颜色排除与重映射。
// 与参考项目 handleToggleExcludeColor 行为一致：
//  1. 从初始网格颜色集合开始
//  2. 移除当前要排除的颜色 + 其他已排除颜色
//  3. 剩余颜色构成重映射目标调色板
//  4. 若目标调色板为空，则阻止排除（返回 false）
//  5. 对使用排除色的单元格，就近重映射到目标调色板
//
// 参数：
//   - grid: 当前网格数据（会被修改）
//   - initialGridColors: 初始网格颜色集合（hex）
//   - excludedColors: 当前已排除颜色集合（hex）
//   - excludeHex: 本次要排除的颜色（hex）
//   - fullPalette: 完整调色板（用于查找 RGB）
//
// 返回是否成功排除。
func RemapExcludedColor(grid *Grid, initialGridColors map[string]bool, excludedColors map[string]bool, excludeHex string, fullPalette []palette.PaletteColor) bool {
	// 1. 从初始网格颜色集合开始
	potentialRemap := make(map[string]bool)
	for k := range initialGridColors {
		potentialRemap[k] = true
	}

	// 2. 移除当前要排除的颜色
	delete(potentialRemap, excludeHex)

	// 3. 移除其他已排除颜色
	for k := range excludedColors {
		delete(potentialRemap, k)
	}

	// 4. 构建重映射目标调色板
	remapTarget := make([]palette.PaletteColor, 0, len(potentialRemap))
	for _, pc := range fullPalette {
		if potentialRemap[pc.Hex] {
			remapTarget = append(remapTarget, pc)
		}
	}

	// 5. 关键检查：目标调色板为空则阻止排除
	if len(remapTarget) == 0 {
		return false
	}

	// 查找被排除颜色的 RGB
	var excludedRGB palette.RGB
	found := false
	for _, pc := range fullPalette {
		if pc.Hex == excludeHex {
			excludedRGB = pc.RGB
			found = true
			break
		}
	}
	if !found {
		return false
	}

	// 6. 重映射使用排除色的单元格
	for j := 0; j < grid.M; j++ {
		for i := 0; i < grid.N; i++ {
			cell := grid.Data[j][i]
			if !cell.IsExternal && cell.Color == excludeHex {
				if replacement, ok := palette.FindClosest(excludedRGB, remapTarget); ok {
					grid.Data[j][i] = MappedPixel{
						Key:        replacement.Key,
						Color:      replacement.Hex,
						IsExternal: false,
					}
				}
			}
		}
	}

	return true
}

// RecalculateStats 重新计算颜色统计。
// 返回 colorCounts（hex -> {count, color}）和总颗数。
func RecalculateStats(grid *Grid) (map[string]ColorCount, int) {
	counts := make(map[string]ColorCount)
	total := 0
	for _, row := range grid.Data {
		for _, cell := range row {
			if cell.IsExternal || cell.Key == TransparentKey {
				continue
			}
			hex := cell.Color
			if c, ok := counts[hex]; ok {
				c.Count++
				counts[hex] = c
			} else {
				counts[hex] = ColorCount{Count: 1, Color: hex}
			}
			total++
		}
	}
	return counts, total
}

// ColorCount 颜色统计条目。
type ColorCount struct {
	Count int    `json:"count"`
	Color string `json:"color"`
}

// InitialGridColors 返回网格中最初存在的颜色集合（hex）。
func InitialGridColors(grid *Grid) map[string]bool {
	colors := make(map[string]bool)
	for _, row := range grid.Data {
		for _, cell := range row {
			if cell.IsExternal || cell.Key == TransparentKey {
				continue
			}
			colors[cell.Color] = true
		}
	}
	return colors
}
