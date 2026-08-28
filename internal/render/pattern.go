// Package render 实现图纸与统计图渲染。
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

// DownloadOptions 下载选项。
type DownloadOptions struct {
	ShowGrid        bool   `json:"showGrid"`
	GridInterval    int    `json:"gridInterval"`
	ShowCoordinates bool   `json:"showCoordinates"`
	ShowCellNumbers bool   `json:"showCellNumbers"`
	GridLineColor   string `json:"gridLineColor"`
	IncludeStats    bool   `json:"includeStats"`
}

// DefaultDownloadOptions 默认下载选项。
func DefaultDownloadOptions() DownloadOptions {
	return DownloadOptions{
		ShowGrid:        true,
		GridInterval:    10,
		ShowCoordinates: true,
		ShowCellNumbers: true,
		GridLineColor:   "#CCCCCC",
		IncludeStats:    true,
	}
}

// hexToColor 将 hex 字符串转换为 color.Color。
func hexToColor(hex string) color.Color {
	rgb, err := palette.HexToRGB(hex)
	if err != nil {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return rgb.ToColor()
}

// contrastColor 返回对比色（用于文字）。
func contrastColor(hex string) color.Color {
	rgb, err := palette.HexToRGB(hex)
	if err != nil {
		return color.Black
	}
	luma := (0.2126*float64(rgb.R) + 0.7152*float64(rgb.G) + 0.0722*float64(rgb.B)) / 255
	if luma > 0.5 {
		return color.Black
	}
	return color.White
}

// RenderPattern 渲染带 Key 的图纸 PNG。
// 与参考项目 downloadImage 行为一致：绘制网格、坐标、色号 Key、统计区。
func RenderPattern(grid *pixelate.Grid, counts map[string]pixelate.ColorCount, total int, system palette.ColorSystem, pal []palette.PaletteColor, opts DownloadOptions) ([]byte, error) {
	// 动态单元格尺寸：大网格自动缩小，保证导出图不超过合理尺寸
	const maxGridPx = 3600
	n, m := grid.N, grid.M
	cellSize := 30
	for n*cellSize > maxGridPx && cellSize > 6 {
		cellSize -= 2
	}
	// 色号文字需要至少 8px 才可读；格子太小时不绘制 Key
	showKeys := opts.ShowCellNumbers && cellSize >= 10

	axisLabelSize := 0
	if opts.ShowCoordinates {
		axisLabelSize = 30
	}

	gridWidth := n * cellSize
	gridHeight := m * cellSize

	// 统计区：列数按画布宽度自适应（每列 220px），至少 1 列
	const statsColWidth = 220
	statsCols := (gridWidth + axisLabelSize*2 + 40 - 20) / statsColWidth
	if statsCols < 1 {
		statsCols = 1
	}
	if statsCols > 4 {
		statsCols = 4
	}
	// 画布宽度至少容纳 1 列统计区，避免文本截断
	minWidth := 20 + statsColWidth + 20
	downloadWidth := gridWidth + axisLabelSize*2 + 40
	if downloadWidth < minWidth {
		downloadWidth = minWidth
	}

	statsHeight := 0
	if opts.IncludeStats {
		rows := (len(counts) + statsCols - 1) / statsCols
		if rows == 0 {
			rows = 1
		}
		statsHeight = 50 + rows*30 + 40
	}

	titleBarHeight := 80
	downloadHeight := titleBarHeight + gridHeight + axisLabelSize*2 + statsHeight + 35

	img := image.NewRGBA(image.Rect(0, 0, downloadWidth, downloadHeight))

	// 背景
	drawRect(img, 0, 0, downloadWidth, downloadHeight, color.White)

	// 标题栏
	drawRect(img, 0, 0, downloadWidth, titleBarHeight, color.RGBA{R: 31, G: 41, B: 55, A: 255})
	// 中文标题优先 TTF，回退点阵英文
	if !utils.DrawTextTTF(img, 20, titleBarHeight/2-14, "拼豆图纸", color.White) {
		drawText(img, 20, titleBarHeight/2, "PERLER BEADS PATTERN", color.White, 3)
	}
	drawText(img, 20, titleBarHeight/2+16, fmt.Sprintf("%dx%d %s", n, m, system), color.RGBA{R: 200, G: 200, B: 200, A: 255}, 2)

	// 网格
	gridStartX := axisLabelSize + 20
	gridStartY := titleBarHeight + axisLabelSize + 15

	for j := 0; j < m; j++ {
		for i := 0; i < n; i++ {
			cell := grid.Data[j][i]
			if cell.IsExternal {
				continue
			}
			x := gridStartX + i*cellSize
			y := gridStartY + j*cellSize
			drawRect(img, x, y, cellSize, cellSize, hexToColor(cell.Color))

			if showKeys {
				drawCenteredText(img, x+cellSize/2, y+cellSize/2, cell.Key, contrastColor(cell.Color), 1)
			}
		}
	}

	// 网格线
	if opts.ShowGrid {
		lineColor := hexToColor(opts.GridLineColor)
		for i := 0; i <= n; i++ {
			x := gridStartX + i*cellSize
			drawRect(img, x, gridStartY, 1, gridHeight, lineColor)
		}
		for j := 0; j <= m; j++ {
			y := gridStartY + j*cellSize
			drawRect(img, gridStartX, y, gridWidth, 1, lineColor)
		}
	}

	// 坐标
	if opts.ShowCoordinates {
		drawAxisNumbers(img, n, m, gridStartX, gridStartY, cellSize, titleBarHeight, axisLabelSize)
	}

	// 统计区
	if opts.IncludeStats {
		drawStats(img, counts, total, gridStartX, gridStartY+gridHeight+axisLabelSize, downloadWidth-gridStartX, statsCols)
	}

	// 编码为 PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// palEntry 在调色板中查找 hex 对应的 PaletteColor。
func palEntry(pal []palette.PaletteColor, hex string) (palette.PaletteColor, bool) {
	for _, pc := range pal {
		if pc.Hex == hex {
			return pc, true
		}
	}
	return palette.PaletteColor{}, false
}

// drawRect 绘制实心矩形。
func drawRect(img *image.RGBA, x, y, w, h int, c color.Color) {
	for j := y; j < y+h && j < img.Bounds().Max.Y; j++ {
		for i := x; i < x+w && i < img.Bounds().Max.X; i++ {
			if i >= 0 && j >= 0 {
				img.Set(i, j, c)
			}
		}
	}
}

// drawCenteredText 在指定位置绘制居中文本（简化实现，用像素块模拟）。
func drawCenteredText(img *image.RGBA, cx, cy int, text string, c color.Color, size int) {
	// 简化：使用内置 5x7 点阵字体
	drawText(img, cx, cy, text, c, size)
}

// drawAxisNumbers 绘制坐标轴数字（四边）。
func drawAxisNumbers(img *image.RGBA, n, m, startX, startY, cellSize, titleBarHeight, axisLabelSize int) {
	axisColor := color.RGBA{R: 51, G: 51, B: 51, A: 255}
	gridWidth := n * cellSize
	gridHeight := m * cellSize

	// 顶部 + 底部 X 轴
	for i := 0; i < n; i++ {
		if (i+1)%5 == 0 || i == 0 || i == n-1 { // 每 5 格标注一次，避免过密
			num := fmt.Sprintf("%d", i+1)
			drawText(img, startX+i*cellSize+cellSize/2, titleBarHeight+axisLabelSize/2, num, axisColor, 1)
			drawText(img, startX+i*cellSize+cellSize/2, startY+gridHeight+axisLabelSize/2, num, axisColor, 1)
		}
	}
	// 左侧 + 右侧 Y 轴
	for j := 0; j < m; j++ {
		if (j+1)%5 == 0 || j == 0 || j == m-1 {
			num := fmt.Sprintf("%d", j+1)
			drawText(img, startX/2, startY+j*cellSize+cellSize/2, num, axisColor, 1)
			drawText(img, startX+gridWidth+axisLabelSize/2, startY+j*cellSize+cellSize/2, num, axisColor, 1)
		}
	}
}

// drawStats 绘制颜色统计区（列数自适应，按色号排序）。
func drawStats(img *image.RGBA, counts map[string]pixelate.ColorCount, total int, startX, startY, width, numCols int) {
	if !utils.DrawTextTTF(img, startX+10, startY+12, "颜色统计", color.Black) {
		drawText(img, startX+10, startY+20, "COLOR STATS", color.Black, 2)
	}

	// 排序
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(a, b int) bool { return sortColorKeys(keys[a], keys[b]) })

	const colWidth = 220
	const rowHeight = 30
	col, row := 0, 0
	for _, hex := range keys {
		cc := counts[hex]
		x := startX + 10 + col*colWidth
		y := startY + 40 + row*rowHeight
		drawRect(img, x, y, 18, 18, hexToColor(hex))
		drawRect(img, x, y, 18, 1, color.RGBA{R: 200, G: 200, B: 200, A: 255})
		label := fmt.Sprintf("%s x%d", hex, cc.Count)
		if !utils.DrawTextTTF(img, x+24, y+2, label, color.Black) {
			drawText(img, x+24+90, y+9, label, color.Black, 1)
		}
		col++
		if col >= 4 {
			col = 0
			row++
		}
	}

	// 总计
	footerY := startY + 40 + (row+1)*rowHeight + 4
	footerText := fmt.Sprintf("总计: %d 颗", total)
	footerX := startX + width - 160
	if footerX < startX+10 {
		footerX = startX + 10
	}
	if !utils.DrawTextTTF(img, footerX, footerY, footerText, color.Black) {
		drawText(img, footerX+80, footerY+8, fmt.Sprintf("TOTAL: %d", total), color.Black, 2)
	}
}
