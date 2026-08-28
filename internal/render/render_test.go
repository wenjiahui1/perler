package render

import (
	"testing"

	"perler/internal/pixelate"
)

func TestSortColorKeys(t *testing.T) {
	cases := []struct {
		a, b string
		want bool // sortColorKeys(a, b) 期望值
	}{
		{"A01", "B01", true},
		{"B02", "A10", false},
		{"A02", "A10", true},
		{"A10", "A02", false},
		{"ZG1", "A01", false},
	}
	for _, c := range cases {
		if got := sortColorKeys(c.a, c.b); got != c.want {
			t.Errorf("sortColorKeys(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestSplitKey(t *testing.T) {
	if p, n := splitKey("A01"); p != "A" || n != 1 {
		t.Errorf("splitKey(A01) = %q,%d", p, n)
	}
	if p, n := splitKey("ZG12"); p != "ZG" || n != 12 {
		t.Errorf("splitKey(ZG12) = %q,%d", p, n)
	}
}

func TestRenderStats(t *testing.T) {
	counts := map[string]pixelate.ColorCount{
		"#FF0000": {Count: 10, Color: "#FF0000"},
		"#0000FF": {Count: 5, Color: "#0000FF"},
	}
	data, err := RenderStats(counts, 15, "MARD", nil)
	if err != nil {
		t.Fatalf("RenderStats: %v", err)
	}
	if len(data) == 0 {
		t.Error("RenderStats returned empty data")
	}
	// PNG 魔数校验
	if data[0] != 0x89 || data[1] != 'P' || data[2] != 'N' || data[3] != 'G' {
		t.Error("RenderStats output is not PNG")
	}
}

func TestRenderPattern(t *testing.T) {
	grid := pixelate.NewGrid(3, 2, pixelate.MappedPixel{})
	grid.Data[0][0] = pixelate.MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[0][1] = pixelate.TransparentPixel
	grid.Data[0][2] = pixelate.MappedPixel{Key: "BLUE", Color: "#0000FF"}
	grid.Data[1][0] = pixelate.MappedPixel{Key: "BLUE", Color: "#0000FF"}
	grid.Data[1][1] = pixelate.MappedPixel{Key: "RED", Color: "#FF0000"}
	grid.Data[1][2] = pixelate.MappedPixel{Key: "RED", Color: "#FF0000"}

	counts := map[string]pixelate.ColorCount{
		"#FF0000": {Count: 3, Color: "#FF0000"},
		"#0000FF": {Count: 2, Color: "#0000FF"},
	}

	data, err := RenderPattern(grid, counts, 5, "MARD", nil, DefaultDownloadOptions())
	if err != nil {
		t.Fatalf("RenderPattern: %v", err)
	}
	if data[0] != 0x89 || data[1] != 'P' || data[2] != 'N' || data[3] != 'G' {
		t.Error("RenderPattern output is not PNG")
	}
}
