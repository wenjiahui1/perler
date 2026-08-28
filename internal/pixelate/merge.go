package pixelate

import (
	"perler/internal/palette"
)

// MergeSimilarColors 全局相似颜色合并。
// 与参考项目行为一致：
//  1. 统计初始颜色频率（排除外部/透明）
//  2. 按频率降序排序
//  3. 双重循环：高频色 vs 低频色，距离 < 阈值则低频色替换为高频色
//
// 返回合并后的网格副本。
func MergeSimilarColors(grid *Grid, threshold float64, pal []palette.PaletteColor) *Grid {
	// 构建 key -> RGB 映射（key 为 hex）
	keyToRGB := make(map[string]palette.RGB)
	keyToColor := make(map[string]palette.PaletteColor)
	for _, pc := range pal {
		keyToRGB[pc.Hex] = pc.RGB
		keyToColor[pc.Hex] = pc
	}

	// 统计初始颜色频率
	initialCounts := make(map[string]int)
	for _, row := range grid.Data {
		for _, cell := range row {
			if cell.Key != "" && !cell.IsExternal && cell.Key != TransparentKey {
				initialCounts[cell.Color]++
			}
		}
	}

	// 按频率降序排序
	colorsByFreq := make([]string, 0, len(initialCounts))
	for k := range initialCounts {
		colorsByFreq = append(colorsByFreq, k)
	}
	// 简单插入排序（按频率降序）
	for i := 1; i < len(colorsByFreq); i++ {
		for j := i; j > 0 && initialCounts[colorsByFreq[j]] > initialCounts[colorsByFreq[j-1]]; j-- {
			colorsByFreq[j], colorsByFreq[j-1] = colorsByFreq[j-1], colorsByFreq[j]
		}
	}

	// 复制数据
	merged := make([][]MappedPixel, grid.M)
	for j := range grid.Data {
		merged[j] = make([]MappedPixel, grid.N)
		for i := range grid.Data[j] {
			merged[j][i] = grid.Data[j][i]
		}
	}

	// 已被合并（替换）的颜色集合
	replaced := make(map[string]bool)

	for i := 0; i < len(colorsByFreq); i++ {
		currentKey := colorsByFreq[i]
		if replaced[currentKey] {
			continue
		}
		currentRGB, ok := keyToRGB[currentKey]
		if !ok {
			continue
		}
		for j := i + 1; j < len(colorsByFreq); j++ {
			lowerKey := colorsByFreq[j]
			if replaced[lowerKey] {
				continue
			}
			lowerRGB, ok := keyToRGB[lowerKey]
			if !ok {
				continue
			}
			if currentRGB.Distance(lowerRGB) < threshold {
				replaced[lowerKey] = true
				colorData, ok := keyToColor[currentKey]
				if !ok {
					continue
				}
				for r := 0; r < grid.M; r++ {
					for c := 0; c < grid.N; c++ {
						if merged[r][c].Color == lowerKey {
							merged[r][c] = MappedPixel{
								Key:        colorData.Key,
								Color:      colorData.Hex,
								IsExternal: false,
							}
						}
					}
				}
			}
		}
	}

	return &Grid{Data: merged, N: grid.N, M: grid.M}
}
