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
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	apiHost    = "visual.volcengineapi.com"
	apiRegion  = "cn-north-1"
	apiService = "cv"

	submitAction  = "CVSync2AsyncSubmitTask"
	getResultAct  = "CVSync2AsyncGetResult"
	apiVersion    = "2022-08-31"
	defaultReqKey = "jimeng_t2i_v40"
)

// Client 火山引擎客户端。
type Client struct {
	accessKeyID     string
	secretAccessKey string
	httpClient      *http.Client
}

// New 创建客户端。
func New(accessKeyID, secretAccessKey string) *Client {
	return &Client{
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
		httpClient:      &http.Client{Timeout: 30 * time.Second},
	}
}

// --- 请求/响应结构 ---

type submitTaskRequest struct {
	ReqKey           string   `json:"req_key"`
	BinaryDataBase64 []string `json:"binary_data_base64"`
	Prompt           string   `json:"prompt"`
	Scale            float64  `json:"scale"`
	ForceSingle      bool     `json:"force_single"`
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
	Status    string   `json:"status"`
	ImageURLs []string `json:"image_urls"`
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

// do 发送签名请求并解析 JSON 响应。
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

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http %d: %s", resp.StatusCode, truncate(string(respBody), 200))
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}
	return nil
}

// optimize 提交 AI 优化任务并轮询至完成。
// ctx 可用于取消；轮询间隔 3s，最长 3 分钟（与参考项目一致）。
func (c *Client) optimize(ctx context.Context, imageBase64, prompt string) (*OptimizeResult, error) {
	if prompt == "" {
		prompt = DefaultPrompt
	}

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
	payload := submitTaskRequest{
		ReqKey:           defaultReqKey,
		BinaryDataBase64: []string{imageBase64},
		Prompt:           prompt,
		Scale:            0.5,
		ForceSingle:      true,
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
	payload := map[string]string{
		"req_key": defaultReqKey,
		"task_id": taskID,
	}
	var out getResultResponse
	if err := c.do(ctx, getResultAct, payload, &out); err != nil {
		return false, nil, err
	}
	switch out.Data.Status {
	case "done":
		if len(out.Data.ImageURLs) == 0 {
			return false, nil, fmt.Errorf("task done but no image urls")
		}
		return true, &OptimizeResult{ImageURL: out.Data.ImageURLs[0], TaskID: taskID}, nil
	case "failed":
		return false, nil, fmt.Errorf("task failed: %s", out.Message)
	default:
		// in_queue / generating：继续轮询
		return false, nil, nil
	}
}

// DefaultPrompt 默认优化提示词（与参考项目一致）。
const DefaultPrompt = "图片修改为：chibi画风，背景白底。pixel art style, 16-bit, retro game aesthetic, sharp focus, high contrast, clean lines, detailed pixel art, masterpiece, best quality"

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
