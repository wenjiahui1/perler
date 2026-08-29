// 拼豆底稿生成器 HTTP 服务入口。
package main

import (
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"perler/internal/api"
	"perler/internal/config"
	"perler/internal/palette"
	"perler/internal/service"
	"perler/pkg/third/volcengine"
	"perler/pkg/utils"
)

func main() {
	// 结构化日志：文本输出 + 源码位置（文件:行号），便于定位报错代码
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// 源码路径只保留 文件:行号，去掉完整路径噪音
			if a.Key == slog.SourceKey {
				if src, ok := a.Value.Any().(*slog.Source); ok {
					a.Value = slog.StringValue(src.File + ":" + strconv.Itoa(src.Line))
				}
			}
			return a
		},
	})))

	configPath := flag.String("config", "etc/config.toml", "配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	pal, err := palette.LoadFromFile(cfg.Data.PaletteFile)
	if err != nil {
		log.Fatalf("加载色板数据失败: %v", err)
	}
	log.Printf("色板加载完成: %d 种颜色", pal.Len())

	// 初始化 TrueType 字体（图纸中文渲染；失败时自动回退点阵）
	utils.InitTTF(16)

	// 三方接口：火山引擎 AI（可选，未配置 AK/SK 时 /api/ai-optimize 返回 501）
	// 模型通过环境变量 VOLC_REQ_KEY 选择：seededit_v3.0（默认）/ jimeng_t2i_v40
	var aiOptimizer api.AIOptimizer
	ak, sk := os.Getenv("VOLC_ACCESS_KEY_ID"), os.Getenv("VOLC_SECRET_ACCESS_KEY")
	if ak != "" && sk != "" {
		reqKey := os.Getenv("VOLC_REQ_KEY")
		client := volcengine.NewWithModel(ak, sk, reqKey)
		aiOptimizer = &volcAIAdapter{client: client}
		log.Printf("火山引擎 AI 优化已启用（模型: %s）", client.Model())
	} else {
		log.Printf("未配置 VOLC_ACCESS_KEY_ID / VOLC_SECRET_ACCESS_KEY，AI 优化不可用")
	}

	svc := service.NewPerlerService(pal)
	srv := api.NewServer(svc, aiOptimizer)

	log.Printf("perler server listening on %s", cfg.Server.Addr)
	if err := http.ListenAndServe(cfg.Server.Addr, srv.Handler()); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

// volcAIAdapter 将 volcengine.Client 适配为 api.AIOptimizer 接口。
type volcAIAdapter struct {
	client *volcengine.Client
}

func (a *volcAIAdapter) Optimize(imageBase64, prompt string) (*api.AIOptimizeResult, error) {
	res, err := a.client.Optimize(imageBase64, prompt)
	if err != nil {
		return nil, err
	}
	return &api.AIOptimizeResult{ImageURL: res.ImageURL, TaskID: res.TaskID}, nil
}
