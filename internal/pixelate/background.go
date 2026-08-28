package pixelate

// BackgroundColorKeys 背景色号列表（MARD 体系）。
// 与参考项目 BACKGROUND_COLOR_KEYS 一致。
var BackgroundColorKeys = map[string]bool{
	"T1":  true,
	"H1":  true,
	"T01": true,
	"H01": true,
}

// RemoveBackground 背景移除。
// 从所有边界单元格开始洪水填充，将与边界连通且颜色属于背景色号列表的
// 单元格标记为 IsExternal=true。统计和下载时忽略这些外部单元格。
//
// 与参考项目行为一致：从边界开始，颜色属于背景色号列表的连通区域标记为外部。
func RemoveBackground(grid *Grid, isBackgroundKey func(key string) bool) *Grid {
	if isBackgroundKey == nil {
		isBackgroundKey = func(key string) bool {
			return BackgroundColorKeys[key]
		}
	}

	visited := make([][]bool, grid.M)
	for j := range visited {
		visited[j] = make([]bool, grid.N)
	}

	// 从所有边界单元格开始
	stack := make([][2]int, 0)
	push := func(r, c int) {
		if r < 0 || r >= grid.M || c < 0 || c >= grid.N || visited[r][c] {
			return
		}
		cell := grid.Data[r][c]
		if cell.IsExternal || cell.Key == TransparentKey {
			return
		}
		if !isBackgroundKey(cell.Key) {
			return
		}
		visited[r][c] = true
		stack = append(stack, [2]int{r, c})
	}

	// 边界单元格
	for c := 0; c < grid.N; c++ {
		push(0, c)
		if grid.M > 1 {
			push(grid.M-1, c)
		}
	}
	for r := 1; r < grid.M-1; r++ {
		push(r, 0)
		if grid.N > 1 {
			push(r, grid.N-1)
		}
	}

	// 洪水填充
	for len(stack) > 0 {
		cell := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		r, c := cell[0], cell[1]
		grid.Data[r][c].IsExternal = true
		push(r-1, c)
		push(r+1, c)
		push(r, c-1)
		push(r, c+1)
	}

	return grid
}

// AutoRemoveBackground 一键去背景。
// 与参考项目 handleAutoRemoveBackground 行为一致：
//  1. 统计边界单元格颜色频率
//  2. 取出现最多的颜色作为背景色
//  3. 从边界洪水填充，将连通且为该颜色的单元格置为透明
//
// 返回是否成功识别并移除了背景。
func AutoRemoveBackground(grid *Grid) bool {
	// 统计边界颜色频率
	borderCounts := make(map[string]int)
	countBorder := func(r, c int) {
		if r < 0 || r >= grid.M || c < 0 || c >= grid.N {
			return
		}
		cell := grid.Data[r][c]
		if cell.IsExternal || cell.Key == TransparentKey {
			return
		}
		borderCounts[cell.Color]++
	}

	for c := 0; c < grid.N; c++ {
		countBorder(0, c)
		if grid.M > 1 {
			countBorder(grid.M-1, c)
		}
	}
	for r := 1; r < grid.M-1; r++ {
		countBorder(r, 0)
		if grid.N > 1 {
			countBorder(r, grid.N-1)
		}
	}

	if len(borderCounts) == 0 {
		return false
	}

	// 取出现最多的颜色
	targetColor := ""
	maxCount := -1
	for color, count := range borderCounts {
		if count > maxCount {
			maxCount = count
			targetColor = color
		}
	}

	// 从边界洪水填充
	visited := make([][]bool, grid.M)
	for j := range visited {
		visited[j] = make([]bool, grid.N)
	}
	stack := make([][2]int, 0)
	pushIfTarget := func(r, c int) {
		if r < 0 || r >= grid.M || c < 0 || c >= grid.N || visited[r][c] {
			return
		}
		cell := grid.Data[r][c]
		if cell.IsExternal || cell.Color != targetColor {
			return
		}
		visited[r][c] = true
		stack = append(stack, [2]int{r, c})
	}

	for c := 0; c < grid.N; c++ {
		pushIfTarget(0, c)
		if grid.M > 1 {
			pushIfTarget(grid.M-1, c)
		}
	}
	for r := 1; r < grid.M-1; r++ {
		pushIfTarget(r, 0)
		if grid.N > 1 {
			pushIfTarget(r, grid.N-1)
		}
	}

	if len(stack) == 0 {
		return false
	}

	for len(stack) > 0 {
		cell := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		r, c := cell[0], cell[1]
		grid.Data[r][c] = TransparentPixel
		pushIfTarget(r-1, c)
		pushIfTarget(r+1, c)
		pushIfTarget(r, c-1)
		pushIfTarget(r, c+1)
	}

	return true
}
