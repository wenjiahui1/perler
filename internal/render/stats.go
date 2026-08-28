package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sort"

	"perler/internal/palette"
	"perler/internal/pixelate"
	"perler/pkg/utils"
)

// RenderStats 渲染颜色统计图 PNG。
// 与参考项目统计图下载行为一致：色块 + 色号 + 数量列表。
func RenderStats(counts map[string]pixelate.ColorCount, total int, system palette.ColorSystem, pal []palette.PaletteColor) ([]byte, error) {
	// 排序颜色键（按色号排序）
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool {
		return sortColorKeys(keys[a], keys[b])
	})

	const colWidth = 220
	const rowHeight = 30
	const padding = 20
	const titleHeight = 40
	const footerHeight = 40

	numCols := 4
	numRows := (len(keys) + numCols - 1) / numCols
	if numRows == 0 {
		numRows = 1
	}

	width := padding*2 + numCols*colWidth
	height := titleHeight + numRows*rowHeight + footerHeight + padding*2

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	drawRect(img, 0, 0, width, height, color.White)

	// 标题
	if !utils.DrawTextCenteredTTF(img, width/2, padding+15, "颜色统计图", color.Black) {
		drawText(img, width/2, padding+15, "COLOR STATS", color.Black, 2)
	}

	// 色块列表
	for idx, hex := range keys {
		cc := counts[hex]
		col := idx % numCols
		row := idx / numCols
		x := padding + col*colWidth
		y := titleHeight + padding + row*rowHeight

		drawRect(img, x, y, 18, 18, hexToColor(hex))
		drawRect(img, x, y, 18, 1, color.RGBA{R: 200, G: 200, B: 200, A: 255})

		// 色号 + 数量（TTF 左上角定位；回退点阵居中定位）
		label := fmt.Sprintf("%s x%d", hex, cc.Count)
		if !utils.DrawTextTTF(img, x+24, y+2, label, color.Black) {
			drawText(img, x+24+90, y+9, label, color.Black, 1)
		}
	}

	// 总计
	footerY := titleHeight + padding + numRows*rowHeight + 12
	if !utils.DrawTextTTF(img, width-padding-140, footerY, fmt.Sprintf("总计: %d 颗", total), color.Black) {
		drawText(img, width-padding-80, footerY+8, fmt.Sprintf("TOTAL: %d", total), color.Black, 2)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// sortColorKeys 按色号排序（字母前缀 + 数字）。
func sortColorKeys(a, b string) bool {
	// 提取前缀和数字
	prefixA, numA := splitKey(a)
	prefixB, numB := splitKey(b)
	if prefixA != prefixB {
		return prefixA < prefixB
	}
	return numA < numB
}

// splitKey 将色号拆分为字母前缀和数字部分。
func splitKey(key string) (string, int) {
	i := 0
	for i < len(key) && key[i] >= 'A' && key[i] <= 'Z' {
		i++
	}
	prefix := key[:i]
	num := 0
	for _, ch := range key[i:] {
		if ch >= '0' && ch <= '9' {
			num = num*10 + int(ch-'0')
		}
	}
	return prefix, num
}
