# AGENTS.md

拼豆底稿生成器（Perler Beads Generator）的 Go 后端项目。本文件为所有 AI 编码代理（Copilot、Cursor、Claude Code 等）提供在本仓库工作的指导。

## 项目定位

生成拼豆图纸的 Web 工具，解决市面拼豆软件痛点：颜色识别不准、灰色毛状边界线、无法合并同色系、手动着色难、无采购清单、限制导出打印。

- **参考项目**：`../perler-beads-ai`（Next.js/TypeScript 版），核心算法、色号映射表、PRD 均可复用
- **技术栈**：Go 1.22+，`net/http` 标准库，图像处理用标准库 `image`/`image/color`/`image/png`/`image/jpeg`，避免重型依赖
- **部署**：单二进制，可静态部署

## 目录结构

```
perler/
├── cmd/server/main.go      # 入口，HTTP 服务
├── internal/
│   ├── palette/            # 色板数据与映射（palette.go, mapping.go）
│   ├── pixelate/           # 像素化核心算法（dominant, merge, background, remap）
│   ├── render/             # 图纸/统计图渲染（pattern.go, stats.go）
│   └── api/                # HTTP 接口（handlers.go）
├── data/色号对应表.csv      # 五套色号体系对应关系（MARD/COCO/漫漫/盼盼/咪小窝）
└── go.mod
```

## 核心算法（与参考项目行为一致）

1. **初始颜色映射**：局部 max pooling（每单元取像素频率最高的 RGB），用 RGB 欧氏距离查找最近色号。**不要用 mean 池化**（会产生黑色毛边）。
2. **区域颜色合并**：从未访问单元格开始 BFS，合并欧氏距离小于阈值的邻近单元格为区域，区域统一设为出现次数最多的色号。
3. **背景移除**：定义背景色号列表，从所有边界单元格洪水填充，标记与边界连通且属于背景色号的单元格为"外部"，统计/下载时忽略。
4. **颜色排除与重映射**：仅在图像处理后最初存在的颜色中，排除已排除颜色的子集里寻找替换色。

## 开发约定

- 核心算法放 `internal/`，`cmd/` 只做入口
- 图像处理优先标准库，不引入重型依赖
- 颜色距离统一用 RGB 欧氏距离
- 保持与参考项目算法行为一致，便于对照测试
- 完整规范见 `.agents/skills/code-review/SKILL.md`（Go 编码规范）与 `.cursor/rules/`（编码/测试/Git 规范）

## 构建与测试

```bash
go build ./...      # 构建
go vet ./...        # 静态检查
go test ./...       # 测试
go run ./cmd/server # 启动服务（默认 :8080）
```

## 数据文件

- `data/色号对应表.csv`：从参考项目 `perler-beads-ai/色号对应表.csv` 复制
- 色板组合（168/144/96 色等）定义在代码中，参考 `perler-beads-ai/src/app/colorSystemMapping.json`

## 参考文档

- `CLAUDE.md`：项目定位、功能清单、算法说明
- `../perler-beads-ai/`：参考项目（含 PRD、算法、色号表）
- `../perler-beads-ai/微信小程序开发方案.txt`：小程序 PRD
- `../perler-beads-ai/docs/产品体验流程与API时序图.md`：产品流程与 API 时序

## 许可证

Apache 2.0
