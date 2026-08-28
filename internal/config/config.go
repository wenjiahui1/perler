// Package config 加载 etc/ 目录下的 TOML 配置。
// 仅使用标准库实现极简 TOML 解析（key = value），满足本项目配置需求。
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config 应用配置。
type Config struct {
	Server ServerConfig `toml:"server"`
	Data   DataConfig   `toml:"data"`
}

// ServerConfig HTTP 服务配置。
type ServerConfig struct {
	Addr string // 监听地址，如 ":8080"
}

// DataConfig 数据文件配置。
type DataConfig struct {
	PaletteFile string // 色号映射 JSON 路径
}

// Default 返回默认配置。
func Default() *Config {
	return &Config{
		Server: ServerConfig{Addr: ":8080"},
		Data:   DataConfig{PaletteFile: "data/colorSystemMapping.json"},
	}
}

// Load 从 TOML 文件加载配置，未指定的项使用默认值。
func Load(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if err := cfg.parse(string(data)); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

// parse 解析极简 TOML：支持 [section] 与 key = value（字符串/整数）。
func (c *Config) parse(text string) error {
	section := ""
	for lineNo, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		eq := strings.Index(line, "=")
		if eq < 0 {
			return fmt.Errorf("line %d: expected key = value", lineNo+1)
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		val = strings.Trim(val, `"'`)
		if err := c.set(section, key, val); err != nil {
			return fmt.Errorf("line %d: %w", lineNo+1, err)
		}
	}
	return nil
}

func (c *Config) set(section, key, val string) error {
	switch section + "." + key {
	case "server.addr":
		c.Server.Addr = val
	case "data.palette_file":
		c.Data.PaletteFile = val
	default:
		// 未知配置项忽略，保持向前兼容
	}
	return nil
}

// Int 辅助：字符串转整数（预留）。
func Int(s string) (int, error) {
	return strconv.Atoi(s)
}
