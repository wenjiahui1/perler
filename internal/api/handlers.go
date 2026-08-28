// Package api 实现 HTTP handler 层：解析请求、调用 service、返回响应。
package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"perler/internal/palette"
	"perler/internal/pixelate"
	"perler/internal/render"
	"perler/internal/service"
	"perler/pkg/utils"
)

// Server HTTP 服务（handler 层）。
type Server struct {
	svc      *service.PerlerService
	aiClient AIOptimizer // 可为 nil（未配置三方接口时）
	mux      *http.ServeMux
}

// AIOptimizer AI 优化能力接口（由 pkg/third 实现，handler 依赖抽象）。
type AIOptimizer interface {
	Optimize(imageBase64, prompt string) (*AIOptimizeResult, error)
}

// AIOptimizeResult AI 优化结果。
type AIOptimizeResult struct {
	ImageURL string
	TaskID   string
}

// NewServer 创建 HTTP 服务。aiOptimizer 可为 nil。
func NewServer(svc *service.PerlerService, aiOptimizer AIOptimizer) *Server {
	s := &Server{
		svc:      svc,
		aiClient: aiOptimizer,
		mux:      http.NewServeMux(),
	}
	s.routes()
	return s
}

// Handler 返回 HTTP handler。
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/palette", s.handlePalette)
	s.mux.HandleFunc("/api/pixelate", s.handlePixelate)
	s.mux.HandleFunc("/api/pattern", s.handlePattern)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	s.mux.HandleFunc("/api/remap", s.handleRemap)
	s.mux.HandleFunc("/api/remove-background", s.handleRemoveBackground)
	s.mux.HandleFunc("/api/ai-optimize", s.handleAIOptimize)
	s.mux.HandleFunc("/api/fetch-image", s.handleFetchImage)
	s.mux.Handle("/static/", StaticHandler())
	s.mux.HandleFunc("/", s.handleIndex)
}

// --- 请求/响应类型 ---

type pixelateRequest struct {
	ImageBase64  string   `json:"imageBase64"`
	Granularity  int      `json:"granularity"`
	Threshold    int      `json:"threshold"`
	Mode         string   `json:"mode"`
	ColorSystem  string   `json:"colorSystem"`
	PaletteHexes []string `json:"paletteHexes"` // 自定义色板过滤；空=全部
}

type pixelateResponse struct {
	Grid        [][]pixelate.MappedPixel       `json:"grid"`
	N           int                            `json:"n"`
	M           int                            `json:"m"`
	ColorCounts map[string]pixelate.ColorCount `json:"colorCounts"`
	TotalCount  int                            `json:"totalCount"`
}

type gridRequest struct {
	Grid        [][]pixelate.MappedPixel       `json:"grid"`
	ColorCounts map[string]pixelate.ColorCount `json:"colorCounts"`
	TotalCount  int                            `json:"totalCount"`
	ColorSystem string                         `json:"colorSystem"`
}

type remapRequest struct {
	Grid              [][]pixelate.MappedPixel `json:"grid"`
	InitialGridColors []string                 `json:"initialGridColors"`
	ExcludedColors    []string                 `json:"excludedColors"`
	ExcludeHex        string                   `json:"excludeHex"`
	ColorSystem       string                   `json:"colorSystem"`
}

type aiOptimizeRequest struct {
	ImageBase64 string `json:"imageBase64"`
	Prompt      string `json:"prompt"`
}

// --- Handlers ---

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handlePalette(w http.ResponseWriter, r *http.Request) {
	system := palette.ColorSystem(r.URL.Query().Get("system"))
	if system == "" {
		system = palette.MARD
	}
	colors := s.svc.Palette().BuildPalette(system)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"system": system,
		"colors": colors,
		"count":  len(colors),
	})
}

func (s *Server) handlePixelate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req pixelateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	img, err := utils.DecodeImageDataURL(req.ImageBase64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid image: "+err.Error())
		return
	}

	result, err := s.svc.Pixelate(service.PixelateParams{
		Image:        img,
		Granularity:  req.Granularity,
		Threshold:    req.Threshold,
		Mode:         req.Mode,
		ColorSystem:  req.ColorSystem,
		PaletteHexes: req.PaletteHexes,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, pixelateResponse{
		Grid:        result.Grid.Data,
		N:           result.Grid.N,
		M:           result.Grid.M,
		ColorCounts: result.ColorCounts,
		TotalCount:  result.TotalCount,
	})
}

func (s *Server) handlePattern(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		gridRequest
		Options render.DownloadOptions `json:"options"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	grid, err := gridFromRows(req.Grid)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	data, err := s.svc.RenderPattern(service.RenderPatternParams{
		Grid:        grid,
		ColorCounts: req.ColorCounts,
		TotalCount:  req.TotalCount,
		ColorSystem: req.ColorSystem,
		Options:     req.Options,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "render pattern: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=bead-pattern-%dx%d.png", grid.N, grid.M))
	w.Write(data)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req gridRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	data, err := s.svc.RenderStats(req.ColorCounts, req.TotalCount, req.ColorSystem)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "render stats: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", "attachment; filename=bead-stats.png")
	w.Write(data)
}

func (s *Server) handleRemap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req remapRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	grid, err := gridFromRows(req.Grid)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	counts, total, err := s.svc.RemapExcluded(service.RemapParams{
		Grid:              grid,
		InitialGridColors: req.InitialGridColors,
		ExcludedColors:    req.ExcludedColors,
		ExcludeHex:        req.ExcludeHex,
		ColorSystem:       req.ColorSystem,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, pixelateResponse{
		Grid:        grid.Data,
		N:           grid.N,
		M:           grid.M,
		ColorCounts: counts,
		TotalCount:  total,
	})
}

func (s *Server) handleRemoveBackground(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req gridRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	grid, err := gridFromRows(req.Grid)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	removed, counts, total := s.svc.RemoveBackground(grid, req.ColorSystem)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"grid":        grid.Data,
		"n":           grid.N,
		"m":           grid.M,
		"colorCounts": counts,
		"totalCount":  total,
		"removed":     removed,
	})
}

// handleAIOptimize AI 图片优化（火山引擎即梦）。
// 未配置三方客户端时返回 501。
func (s *Server) handleAIOptimize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if s.aiClient == nil {
		writeError(w, http.StatusNotImplemented, "AI optimize not configured (set VOLC_ACCESS_KEY_ID / VOLC_SECRET_ACCESS_KEY)")
		return
	}
	var req aiOptimizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if req.ImageBase64 == "" {
		writeError(w, http.StatusBadRequest, "missing imageBase64")
		return
	}

	result, err := s.aiClient.Optimize(req.ImageBase64, req.Prompt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ai optimize: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"imageUrl": result.ImageURL,
		"taskId":   result.TaskID,
	})
}

// handleFetchImage 代理下载远程图片并转为 data URL。
// 用于 AI 优化结果图（避免浏览器跨域限制），与参考项目 downloadImageAsDataURL 一致。
func (s *Server) handleFetchImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if req.URL == "" {
		writeError(w, http.StatusBadRequest, "missing url")
		return
	}
	// 仅允许 http/https
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		writeError(w, http.StatusBadRequest, "invalid url scheme")
		return
	}

	data, contentType, err := utils.FetchImage(r.Context(), req.URL)
	if err != nil {
		writeError(w, http.StatusBadGateway, "fetch image: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"dataUrl": fmt.Sprintf("data:%s;base64,%s", contentType, base64.StdEncoding.EncodeToString(data)),
	})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(IndexHTML())
}

// --- 工具函数 ---

// gridFromRows 将 JSON 行数据转换为 Grid 并校验非空。
func gridFromRows(rows [][]pixelate.MappedPixel) (*pixelate.Grid, error) {
	if len(rows) == 0 || len(rows[0]) == 0 {
		return nil, fmt.Errorf("empty grid")
	}
	return &pixelate.Grid{Data: rows, N: len(rows[0]), M: len(rows)}, nil
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
