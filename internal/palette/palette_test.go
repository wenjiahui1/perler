package palette

import (
	"os"
	"path/filepath"
	"testing"
)

const testJSON = `{
  "#FAF4C8": { "MARD": "A01", "COCO": "E02", "漫漫": "E2", "盼盼": "65", "咪小窝": "77" },
  "#FBED56": { "MARD": "A04", "COCO": "E07", "漫漫": "B3", "盼盼": "3", "咪小窝": "3" },
  "#000000": { "MARD": "M15", "COCO": "K39", "漫漫": "D36", "盼盼": "289", "咪小窝": "289" }
}`

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "palette.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	return path
}

func TestLoadFromFile(t *testing.T) {
	p, err := LoadFromFile(writeTemp(t, testJSON))
	if err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}
	if got := p.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
}

func TestEntry(t *testing.T) {
	p, _ := LoadFromFile(writeTemp(t, testJSON))
	e, ok := p.Entry("#faf4c8") // 大小写不敏感
	if !ok {
		t.Fatal("Entry(#faf4c8) not found")
	}
	if e.MARD != "A01" || e.COCO != "E02" {
		t.Errorf("entry = %+v, want MARD=A01 COCO=E02", e)
	}
	if _, ok := p.Entry("#123456"); ok {
		t.Error("Entry(#123456) should not exist")
	}
}

func TestKey(t *testing.T) {
	e := ColorEntry{MARD: "A01", COCO: "E02"}
	if got := e.Key(MARD); got != "A01" {
		t.Errorf("Key(MARD) = %q, want A01", got)
	}
	if got := e.Key(COCO); got != "E02" {
		t.Errorf("Key(COCO) = %q, want E02", got)
	}
}

func TestHexToRGB(t *testing.T) {
	cases := []struct {
		in      string
		r, g, b uint8
		err     bool
	}{
		{"#FF0000", 255, 0, 0, false},
		{"00ff00", 0, 255, 0, false},
		{"#000000", 0, 0, 0, false},
		{"#FFF", 0, 0, 0, true},
		{"xyz", 0, 0, 0, true},
	}
	for _, c := range cases {
		rgb, err := HexToRGB(c.in)
		if c.err {
			if err == nil {
				t.Errorf("HexToRGB(%q) expected error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("HexToRGB(%q): %v", c.in, err)
			continue
		}
		if rgb.R != c.r || rgb.G != c.g || rgb.B != c.b {
			t.Errorf("HexToRGB(%q) = %v, want (%d,%d,%d)", c.in, rgb, c.r, c.g, c.b)
		}
	}
}

func TestRGBToHex(t *testing.T) {
	if got := RGBToHex(RGB{255, 0, 0}); got != "#FF0000" {
		t.Errorf("RGBToHex = %q, want #FF0000", got)
	}
}

func TestDistance(t *testing.T) {
	black := RGB{R: 0, G: 0, B: 0}
	white := RGB{R: 255, G: 255, B: 255}
	if d := black.Distance(black); d != 0 {
		t.Errorf("same color distance = %v, want 0", d)
	}
	// sqrt(255² * 3) ≈ 441.67
	if d := black.Distance(white); d < 441.6 || d > 441.7 {
		t.Errorf("black-white distance = %v, want ~441.67", d)
	}
}

func TestFindClosest(t *testing.T) {
	pal := []PaletteColor{
		{Key: "RED", Hex: "#FF0000", RGB: RGB{255, 0, 0}},
		{Key: "BLUE", Hex: "#0000FF", RGB: RGB{0, 0, 255}},
	}
	got, ok := FindClosest(RGB{250, 10, 10}, pal)
	if !ok || got.Key != "RED" {
		t.Errorf("FindClosest = %+v ok=%v, want RED", got, ok)
	}
	if _, ok := FindClosest(RGB{0, 0, 0}, nil); ok {
		t.Error("FindClosest with empty palette should return false")
	}
}

func TestBuildPalette(t *testing.T) {
	p, _ := LoadFromFile(writeTemp(t, testJSON))
	colors := p.BuildPalette(MARD)
	if len(colors) != 3 {
		t.Fatalf("BuildPalette len = %d, want 3", len(colors))
	}
	if colors[0].Key != "A01" || colors[0].Hex != "#FAF4C8" {
		t.Errorf("colors[0] = %+v, want A01 #FAF4C8", colors[0])
	}
}

func TestGetColorKeyByHex(t *testing.T) {
	p, _ := LoadFromFile(writeTemp(t, testJSON))
	if got := p.GetColorKeyByHex("#FBED56", PanPan); got != "3" {
		t.Errorf("GetColorKeyByHex = %q, want 3", got)
	}
	if got := p.GetColorKeyByHex("#123456", MARD); got != "?" {
		t.Errorf("GetColorKeyByHex unknown = %q, want ?", got)
	}
}
