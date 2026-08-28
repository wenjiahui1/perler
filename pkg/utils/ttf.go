package utils

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts/*
var fontFS embed.FS

var (
	fontOnce    sync.Once
	ttfFace     font.Face
	ttfFaceSize = 14
)

// InitTTF 初始化 TrueType 字体。
// 优先使用系统字体（Windows 微软雅黑 / macOS 苹方 / Linux Noto），失败时尝试内嵌字体，
// 全部失败则回退到点阵字体（DrawText 不受影响）。
func InitTTF(size float64) {
	fontOnce.Do(func() {
		ttfFaceSize = int(size)
		face, err := loadSystemFont(size)
		if err != nil {
			log.Printf("系统字体加载失败，尝试内嵌字体: %v", err)
			face, err = loadEmbeddedFont(size)
			if err != nil {
				log.Printf("内嵌字体加载失败，中文将回退为点阵字体: %v", err)
				return
			}
		}
		ttfFace = face
		log.Printf("TrueType 字体加载成功（支持中文渲染）")
	})
}

// loadSystemFont 尝试加载各平台常见中文字体。
func loadSystemFont(size float64) (font.Face, error) {
	candidates := []string{}
	switch runtime.GOOS {
	case "windows":
		candidates = []string{
			`C:\Windows\Fonts\msyh.ttc`,   // 微软雅黑
			`C:\Windows\Fonts\msyhbd.ttc`, // 微软雅黑粗体
			`C:\Windows\Fonts\simhei.ttf`, // 黑体
			`C:\Windows\Fonts\simsun.ttc`, // 宋体
		}
	case "darwin":
		candidates = []string{
			"/System/Library/Fonts/PingFang.ttc",
			"/System/Library/Fonts/STHeiti Light.ttc",
		}
	default: // linux
		candidates = []string{
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		face, err := parseFont(data, size)
		if err != nil {
			continue
		}
		return face, nil
	}
	return nil, fmt.Errorf("no system CJK font found in %v", candidates)
}

// loadEmbeddedFont 加载内嵌字体（fonts/ 目录，可选）。
func loadEmbeddedFont(size float64) (font.Face, error) {
	entries, err := fontFS.ReadDir("fonts")
	if err != nil || len(entries) == 0 {
		return nil, fmt.Errorf("no embedded fonts")
	}
	for _, e := range entries {
		data, err := fontFS.ReadFile(filepath.Join("fonts", e.Name()))
		if err != nil {
			continue
		}
		face, err := parseFont(data, size)
		if err != nil {
			continue
		}
		return face, nil
	}
	return nil, fmt.Errorf("embedded fonts failed to parse")
}

// parseFont 解析字体数据（支持 .ttf/.ttc 集合，取第一个 face）。
func parseFont(data []byte, size float64) (font.Face, error) {
	f, err := opentype.ParseCollection(data)
	if err != nil {
		// 单字体文件
		single, err2 := opentype.Parse(data)
		if err2 != nil {
			return nil, fmt.Errorf("parse font: %v / %v", err, err2)
		}
		return opentype.NewFace(single, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingFull,
		})
	}
	if f.NumFonts() == 0 {
		return nil, fmt.Errorf("empty font collection")
	}
	face0, err := f.Font(0)
	if err != nil {
		return nil, fmt.Errorf("font 0: %w", err)
	}
	return opentype.NewFace(face0, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

// HasTTF 返回 TrueType 字体是否可用。
func HasTTF() bool { return ttfFace != nil }

// MeasureText 测量文本宽度（像素）。
func MeasureText(text string) int {
	if ttfFace == nil {
		return len([]rune(text)) * 6 // 点阵估算
	}
	d := &font.Drawer{Face: ttfFace}
	return d.MeasureString(text).Ceil()
}

// DrawTextTTF 使用 TrueType 字体在 (x, y) 左上角位置绘制文本（支持中文）。
// 字体不可用时返回 false（调用方可回退点阵）。
func DrawTextTTF(img *image.RGBA, x, y int, text string, c color.Color) bool {
	if ttfFace == nil || text == "" {
		return false
	}

	// 测量尺寸
	d := &font.Drawer{Face: ttfFace}
	w := d.MeasureString(text).Ceil()
	metrics := ttfFace.Metrics()
	h := metrics.Ascent.Ceil() + metrics.Descent.Ceil()

	// 离屏渲染（透明背景）
	bounds := image.Rect(0, 0, w+2, h+2)
	tmp := image.NewRGBA(bounds)
	draw.Draw(tmp, bounds, image.Transparent, image.Point{}, draw.Src)

	dr := &font.Drawer{
		Dst:  tmp,
		Src:  image.NewUniform(c),
		Face: ttfFace,
		Dot:  fixed.P(1, metrics.Ascent.Ceil()),
	}
	dr.DrawString(text)

	// 合成到目标图
	draw.Draw(img, image.Rect(x, y, x+w+2, y+h+2), tmp, image.Point{}, draw.Over)
	return true
}

// DrawTextCenteredTTF 居中绘制文本（支持中文），失败返回 false。
func DrawTextCenteredTTF(img *image.RGBA, cx, cy int, text string, c color.Color) bool {
	if ttfFace == nil {
		return false
	}
	w := MeasureText(text)
	metrics := ttfFace.Metrics()
	h := metrics.Ascent.Ceil() + metrics.Descent.Ceil()
	return DrawTextTTF(img, cx-w/2, cy-h/2, text, c)
}

var _ = bytes.MinRead
