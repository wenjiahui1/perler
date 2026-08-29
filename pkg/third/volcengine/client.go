// Package volcengine 封装火山引擎即梦 AI 图像生成接口。
// 移植自参考项目 perler-beads-ai functions/api/ai-optimize.ts。
package volcengine

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	apiHost    = "visual.volcengineapi.com"
	apiRegion  = "cn-north-1"
	apiService = "cv"

	submitAction = "CVSync2AsyncSubmitTask"
	getResultAct = "CVSync2AsyncGetResult"
	apiVersion   = "2022-08-31"
)

// 支持的模型 req_key。
const (
	// ReqKeySeedEdit3 SeedEdit 3.0 指令编辑模型（图生图）。
	ReqKeySeedEdit3 = "seededit_v3.0"
	// ReqKeyJimengV40 即梦 4.0 文生图/图生图。
	ReqKeyJimengV40 = "jimeng_t2i_v40"
)

// SeedEdit 3.0 输入图限制（官方文档）。
const (
	maxImageBytes = 5 << 20 // 5MB
)

// Client 火山引擎客户端。
type Client struct {
	accessKeyID     string
	secretAccessKey string
	reqKey          string // 模型标识，默认 ReqKeySeedEdit3
	httpClient      *http.Client
}

// New 创建客户端，默认使用 SeedEdit 3.0。
func New(accessKeyID, secretAccessKey string) *Client {
	return NewWithModel(accessKeyID, secretAccessKey, ReqKeySeedEdit3)
}

// NewWithModel 创建指定模型的客户端。
func NewWithModel(accessKeyID, secretAccessKey, reqKey string) *Client {
	if reqKey == "" {
		reqKey = ReqKeySeedEdit3
	}
	return &Client{
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
		reqKey:          reqKey,
		httpClient:      &http.Client{Timeout: 30 * time.Second},
	}
}

// Model 返回当前使用的模型 req_key。
func (c *Client) Model() string { return c.reqKey }

// --- 请求/响应结构 ---

type submitTaskRequest struct {
	ReqKey           string   `json:"req_key"`
	BinaryDataBase64 []string `json:"binary_data_base64,omitempty"`
	ImageURLs        []string `json:"image_urls,omitempty"`
	Prompt           string   `json:"prompt"`
	Seed             int      `json:"seed"`
	Scale            float64  `json:"scale"`
}

type taskData struct {
	TaskID string `json:"task_id"`
}

type submitTaskResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Data    taskData `json:"data"`
}

type resultData struct {
	Status           string   `json:"status"`
	ImageURLs        []string `json:"image_urls"`
	BinaryDataBase64 []string `json:"binary_data_base64"`
}

type getResultResponse struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    resultData `json:"data"`
}

// OptimizeResult AI 优化结果。
type OptimizeResult struct {
	ImageURL string
	TaskID   string
}

// --- HMAC-SHA256 V4 签名（与参考项目 generateSignature 一致） ---

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func sha256Hex(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

func uriEscape(s string) string {
	return strings.ReplaceAll(s, "*", "%2A")
}

func queryParamsToString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, uriEscape(k)+"="+uriEscape(params[k]))
	}
	return strings.Join(parts, "&")
}

// sign 生成 V4 签名并设置请求头。
func (c *Client) sign(req *http.Request, body []byte) {
	now := time.Now().UTC()
	xDate := now.Format("20060102T150405Z")
	dateShort := xDate[:8]

	req.Header.Set("X-Date", xDate)
	req.Header.Set("Host", apiHost)
	req.Header.Set("Content-Type", "application/json")

	// 参与签名的 header（host、x-date、content-type）
	signedHeaders := "content-type;host;x-date"
	canonicalHeaders := fmt.Sprintf("content-type:%s\nhost:%s\nx-date:%s\n",
		"application/json", apiHost, xDate)

	query := make(map[string]string)
	for k, vs := range req.URL.Query() {
		if len(vs) > 0 {
			query[k] = vs[0]
		}
	}

	bodyHash := sha256Hex(string(body))
	canonicalRequest := strings.Join([]string{
		"POST",
		req.URL.Path,
		queryParamsToString(query),
		canonicalHeaders,
		signedHeaders,
		bodyHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/%s/request", dateShort, apiRegion, apiService)
	stringToSign := strings.Join([]string{
		"HMAC-SHA256",
		xDate,
		credentialScope,
		sha256Hex(canonicalRequest),
	}, "\n")

	kDate := hmacSHA256([]byte(c.secretAccessKey), dateShort)
	kRegion := hmacSHA256(kDate, apiRegion)
	kService := hmacSHA256(kRegion, apiService)
	kSigning := hmacSHA256(kService, "request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	req.Header.Set("Authorization", fmt.Sprintf(
		"HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.accessKeyID, credentialScope, signedHeaders, signature))
}

// APIError 火山引擎 API 业务错误。
type APIError struct {
	Action     string // 出错的接口名（SubmitTask / GetResult）
	Code       int    // 业务错误码（如 50411）
	Message    string // 原始错误信息
	RequestID  string // 排查用的请求 ID（反馈给火山引擎时需要）
	HTTPStatus int
}

func (e *APIError) Error() string {
	return fmt.Sprintf("volcengine %s failed: http=%d code=%d msg=%q request_id=%s (%s)",
		e.Action, e.HTTPStatus, e.Code, e.Message, e.RequestID, describeErrorCode(e.Code))
}

// describeErrorCode 将官方业务错误码转为可读说明。
// 参考：https://www.volcengine.com/docs/6444/69728
func describeErrorCode(code int) string {
	switch code {
	case 10000:
		return "成功"
	case 50411:
		return "输入图片审核未通过（图片含违规内容，换图重试）"
	case 50511:
		return "输出图片审核未通过（可重试）"
	case 50412:
		return "输入文本审核未通过（修改提示词）"
	case 50512:
		return "输出文本审核未通过"
	case 50413:
		return "文本含敏感词/版权词（修改提示词）"
	case 50429:
		return "QPS 超限（稍后重试）"
	case 50430:
		return "并发超限（免费额度并发=1，等待当前任务完成后再试）"
	case 50500:
		return "服务内部错误"
	case 50501:
		return "服务内部算法错误"
	default:
		return "未知错误"
	}
}

// apiErrorResponse 非 200 响应或业务失败时的 JSON 结构。
type apiErrorResponse struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	RequestID   string `json:"request_id"`
	TimeElapsed string `json:"time_elapsed"`
}

// do 发送签名请求并解析 JSON 响应。
// 非 200 响应返回 *APIError（含官方错误码与 request_id）。
func (c *Client) do(ctx context.Context, action string, payload interface{}, out interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	url := fmt.Sprintf("https://%s/?Action=%s&Version=%s", apiHost, action, apiVersion)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	c.sign(req, body)

	// 请求日志：只记录诊断所需元信息，不记录图片内容与密钥
	logger := slog.Default().With(
		slog.String("module", "volcengine"),
		slog.String("action", action),
		slog.String("model", c.reqKey),
	)
	if pl, ok := payload.(*submitTaskRequest); ok {
		logger.Info("request",
			slog.String("prompt", truncate(pl.Prompt, 60)),
			slog.Int("image_count", len(pl.BinaryDataBase64)+len(pl.ImageURLs)),
			slog.Float64("scale", pl.Scale),
		)
	} else {
		logger.Info("request")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		logger.Error("http request failed", slog.Any("err", err))
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	// 非 200：解析错误 JSON，返回结构化 APIError
	if resp.StatusCode != http.StatusOK {
		apiErr := parseAPIError(action, resp.StatusCode, respBody)
		logger.Error("api error",
			slog.Int("http_status", apiErr.HTTPStatus),
			slog.Int("code", apiErr.Code),
			slog.String("msg", apiErr.Message),
			slog.String("request_id", apiErr.RequestID),
			slog.String("hint", describeErrorCode(apiErr.Code)),
		)
		return apiErr
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		logger.Error("unmarshal response failed",
			slog.Any("err", err),
			slog.String("body", truncate(string(respBody), 300)),
		)
		return fmt.Errorf("unmarshal response: %w", err)
	}

	// 200 但业务码非 10000（如查询到失败状态）：同样返回 APIError
	if er, ok := out.(*apiErrorResponse); ok {
		logger.Info("response",
			slog.Int("code", er.Code),
			slog.String("msg", er.Message),
			slog.String("request_id", er.RequestID),
			slog.String("elapsed", er.TimeElapsed),
		)
	}
	return nil
}

// parseAPIError 从错误响应体提取结构化信息。
// 火山引擎错误响应为 JSON：{"code":50411,"message":"...","request_id":"..."}
// 签名错误等可能返回非 JSON（HTML/纯文本），此时 code 取 0、message 存原始体。
func parseAPIError(action string, httpStatus int, body []byte) *APIError {
	e := &APIError{Action: action, HTTPStatus: httpStatus}
	var parsed apiErrorResponse
	if err := json.Unmarshal(body, &parsed); err == nil && parsed.Code != 0 {
		e.Code = parsed.Code
		e.Message = parsed.Message
		e.RequestID = parsed.RequestID
	} else {
		e.Message = truncate(string(body), 300)
	}
	return e
}

// optimize 提交 AI 优化任务并轮询至完成。
// ctx 可用于取消；轮询间隔 3s，最长 3 分钟（与参考项目一致）。
func (c *Client) optimize(ctx context.Context, imageBase64, prompt string) (*OptimizeResult, error) {
	if prompt == "" {
		prompt = DefaultPrompt
	}

	// 剥离 data URL 前缀（前端传 "data:image/png;base64,xxx"，
	// 火山引擎只接受纯 base64，否则报 50207 Image Decode Error）
	imageBase64 = stripDataURLPrefix(imageBase64)

	// 1. 提交任务
	submitResp, err := c.submitTask(ctx, imageBase64, prompt)
	if err != nil {
		return nil, err
	}

	// 2. 轮询结果
	deadline := time.Now().Add(3 * time.Minute)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(3 * time.Second):
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("task %s timeout after 3m", submitResp.Data.TaskID)
		}

		done, result, err := c.getResult(ctx, submitResp.Data.TaskID)
		if err != nil {
			return nil, err
		}
		if done {
			return result, nil
		}
	}
}

func (c *Client) submitTask(ctx context.Context, imageBase64, prompt string) (*submitTaskResponse, error) {
	// SeedEdit 3.0 输入图限制：仅支持 JPEG/PNG，最大 5MB
	if len(imageBase64) > maxImageBytes/3*4+64 { // base64 膨胀约 4/3，留余量
		return nil, fmt.Errorf("image too large: max 5MB for %s", c.reqKey)
	}
	payload := submitTaskRequest{
		ReqKey:           c.reqKey,
		BinaryDataBase64: []string{imageBase64},
		Prompt:           prompt,
		Seed:             -1, // 随机种子
		Scale:            0.5,
	}
	var out submitTaskResponse
	if err := c.do(ctx, submitAction, payload, &out); err != nil {
		return nil, err
	}
	if out.Code != 10000 {
		return nil, fmt.Errorf("submit failed: code=%d msg=%s", out.Code, out.Message)
	}
	if out.Data.TaskID == "" {
		return nil, fmt.Errorf("submit failed: empty task_id")
	}
	return &out, nil
}

func (c *Client) getResult(ctx context.Context, taskID string) (bool, *OptimizeResult, error) {
	// req_json: return_url=true 请求返回图片链接（24h 有效）；
	// 未配置时部分模型只返回 binary_data_base64
	payload := map[string]string{
		"req_key":  c.reqKey,
		"task_id":  taskID,
		"req_json": `{"return_url":true}`,
	}
	var out getResultResponse
	if err := c.do(ctx, getResultAct, payload, &out); err != nil {
		return false, nil, err
	}
	switch out.Data.Status {
	case "done":
		// 优先用 URL；无 URL 时用 base64 构造 data URL 兜底
		if len(out.Data.ImageURLs) > 0 {
			return true, &OptimizeResult{ImageURL: out.Data.ImageURLs[0], TaskID: taskID}, nil
		}
		if len(out.Data.BinaryDataBase64) > 0 && out.Data.BinaryDataBase64[0] != "" {
			dataURL := "data:image/jpeg;base64," + out.Data.BinaryDataBase64[0]
			return true, &OptimizeResult{ImageURL: dataURL, TaskID: taskID}, nil
		}
		return false, nil, fmt.Errorf("task done but no image data returned (urls=%d, base64=%d)",
			len(out.Data.ImageURLs), len(out.Data.BinaryDataBase64))
	case "failed":
		return false, nil, fmt.Errorf("task failed: %s", out.Message)
	case "not_found":
		return false, nil, fmt.Errorf("task not found (expired or invalid task_id): %s", taskID)
	case "expired":
		return false, nil, fmt.Errorf("task expired, please resubmit: %s", taskID)
	default:
		// in_queue / generating：继续轮询
		return false, nil, nil
	}
}

// DefaultPrompt 默认优化提示词。
// SeedEdit 3.0 是指令编辑模型：建议自然语言单指令、<=120 字符。
const DefaultPrompt = "把图片转换成可爱的chibi风格，白色背景，16-bit像素风"

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// stripDataURLPrefix 剥离 "data:image/png;base64," 前缀，返回纯 base64。
// 输入已是纯 base64 时原样返回。
func stripDataURLPrefix(s string) string {
	if idx := strings.Index(s, ","); idx >= 0 && strings.HasPrefix(s, "data:") {
		return s[idx+1:]
	}
	return s
}
