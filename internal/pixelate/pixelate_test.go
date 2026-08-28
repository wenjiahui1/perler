package pixelate

import (
	"image"
	"image/color"
	"testing"

	"perler/internal/palette"
)

// solidImage 生成纯色测试图。
func solidImage(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

var testPalette = []palette.PaletteColor{
	{Key: "RED", Hex: "#FF0000", RGB: palette.RGB{R: 255, G: 0, B: 0}},
	{Key: "NEAR_RED", Hex: "#F5000A", RGB: palette.RGB{R: 245, G: 0, B: 10}}, // 与 RED 距离 ≈ 14
	{Key: "BLUE", Hex: "#0000FF", RGB: palette.RGB{R: 0, G: 0, B: 255}},
}

func TestCalculatePixelGridDominant(t *testing.T) {
	img := solidImage(100, 100, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	grid := CalculatePixelGrid(img, 10, 10, testPalette, ModeDominant, testPalette[0])

	if grid.N != 10 || grid.M != 10 {
		t.Fatalf("grid size = %dx%d, want 10x10", grid.N, grid.M)
	}
	for j := 0; j < 10; j++ {
		for i := 0; i < 10; i++ {
			cell := grid.Data[j][i]
			if cell.Color != "#FF0000" {
				t.Errorf("cell(%d,%d) = %s, want #FF0000", i, j, cell.Color)
			}
		}
	}
}

func TestCalculatePixelGridTransparent(t *testing.T) {
	img := solidImage(100, 100, color.RGBA{A: 0}) // 全透明
	grid := CalculatePixelGrid(img, 5, 5, testPalette, ModeDominant, testPalette[0])
	for j := 0; j < 5; j++ {
		for i := 0; i < 5; i++ {
			if !grid.Data[j][i].IsExternal {
				t.Errorf("cell(%d,%d) should be external/transparent", i, j)
			}
		}
	}
}

func TestMergeSimilarColors(t *testing.T) {
	grid := NewGrid(2, 1, MappedPixel{})
	grid.Data[0][0] = MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[0][1] = MappedPixel{Key: "NEAR_RED", Color: "#F5000A"} // 与 RED 距离 ≈ 14

	merged := MergeSimilarColors(grid, 30, testPalette)
	if merged.Data[0][1].Color != "#FF0000" {
		t.Errorf("similar color should merge to #FF0000, got %s", merged.Data[0][1].Color)
	}
}

func TestMergeSimilarColorsBeyondThreshold(t *testing.T) {
	grid := NewGrid(2, 1, MappedPixel{})
	grid.Data[0][0] = MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[0][1] = MappedPixel{Key: "BLUE", Color: "#0000FF"}

	merged := MergeSimilarColors(grid, 30, testPalette)
	if merged.Data[0][1].Color != "#0000FF" {
		t.Errorf("distinct color should not merge, got %s", merged.Data[0][1].Color)
	}
}

func TestAutoRemoveBackground(t *testing.T) {
	// 四周白色背景 + 中间红色主体
	grid := NewGrid(5, 5, MappedPixel{})
	for j := 0; j < 5; j++ {
		for i := 0; i < 5; i++ {
			if i >= 2 && i <= 3 && j >= 2 && j <= 3 {
				grid.Data[j][i] = MappedPixel{Key: "RED", Color: "#FF0000"}
			} else {
				grid.Data[j][i] = MappedPixel{Key: "WHITE", Color: "#FFFFFF"}
			}
		}
	}

	ok := AutoRemoveBackground(grid)
	if !ok {
		t.Fatal("AutoRemoveBackground should succeed")
	}
	// 边界白色应被移除
	if !grid.Data[0][0].IsExternal {
		t.Error("corner cell should be external")
	}
	// 中间红色应保留
	if grid.Data[2][2].IsExternal {
		t.Error("center red cell should not be external")
	}
}

func TestRecalculateStats(t *testing.T) {
	grid := NewGrid(3, 1, MappedPixel{})
	grid.Data[0][0] = MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[0][1] = MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[0][2] = TransparentPixel

	counts, total := RecalculateStats(grid)
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if cc, ok := counts["#FF0000"]; !ok || cc.Count != 2 {
		t.Errorf("counts[#FF0000] = %+v, want count 2", cc)
	}
}

func TestRemapExcludedColor(t *testing.T) {
	grid := NewGrid(2, 1, MappedPixel{})
	grid.Data[0][0] = MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[0][1] = MappedPixel{Key: "BLUE", Color: "#0000FF"}

	initial := map[string]bool{"#FF0000": true, "#0000FF": true}
	excluded := map[string]bool{}

	ok := RemapExcludedColor(grid, initial, excluded, "#FF0000", testPalette)
	if !ok {
		t.Fatal("RemapExcludedColor should succeed")
	}
	if grid.Data[0][0].Color != "#0000FF" {
		t.Errorf("red should remap to blue, got %s", grid.Data[0][0].Color)
	}
}

func TestRemapExcludedColorBlocked(t *testing.T) {
	grid := NewGrid(1, 1, MappedPixel{})
	grid.Data[0][0] = MappedPixel{Key: "RED", Color: "#FF0000"}

	initial := map[string]bool{"#FF0000": true}
	// 排除唯一颜色 → 应被阻止
	if RemapExcludedColor(grid, initial, map[string]bool{}, "#FF0000", testPalette) {
		t.Error("excluding the only color should be blocked")
	}
}
