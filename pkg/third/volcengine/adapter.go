package volcengine

import "context"

// AIOptimizeResult 优化结果。
type AIOptimizeResult struct {
	ImageURL string
	TaskID   string
}

// Optimize 无 context 版本，适配 internal/api.AIOptimizer 接口。
// 内部使用 context.Background。
func (c *Client) Optimize(imageBase64, prompt string) (*AIOptimizeResult, error) {
	return c.OptimizeWithContext(context.Background(), imageBase64, prompt)
}

// OptimizeWithContext 带 context 版本。
func (c *Client) OptimizeWithContext(ctx context.Context, imageBase64, prompt string) (*AIOptimizeResult, error) {
	res, err := c.optimize(ctx, imageBase64, prompt)
	if err != nil {
		return nil, err
	}
	return &AIOptimizeResult{ImageURL: res.ImageURL, TaskID: res.TaskID}, nil
}
