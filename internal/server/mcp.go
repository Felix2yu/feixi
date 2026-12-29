// mcp.go 把「飞檄」的检查项、ping 记录、状态翻转、宕机统计、通知与调度预览
// 暴露为 MCP 服务，供 AI 客户端以「查询 → 诊断 → 处置」的流程操作长任务心跳。
//
// 工具直接复用 server 包内的 apiHandler/frontHandler 逻辑与 store/engine 领域层，
// 不写 SQL、不另起检查项实现；/mcp 与 /api/* 共用 FEIXI_TOKEN 令牌门禁。
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Felix2yu/feixi/internal/config"
	"github.com/Felix2yu/feixi/internal/engine"
	"github.com/Felix2yu/feixi/internal/store"
)

type mcpBackend struct {
	db       *store.DB
	cfg      *config.Config
	api      *apiHandler
	front    *frontHandler
	resender Resender
	onPrune  func(int64)
}

type mcpResult struct {
	Text string `json:"text"`
}

func newMCPServer(b *mcpBackend) *sdkmcp.Server {
	s := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "feixi", Version: "1.0.0"}, nil)
	b.registerMCPTools(s)
	b.registerMCPResources(s)
	b.registerMCPPrompts(s)
	return s
}

func mcpHTTPHandler(b *mcpBackend) http.Handler {
	srv := newMCPServer(b)
	return sdkmcp.NewStreamableHTTPHandler(
		func(*http.Request) *sdkmcp.Server { return srv },
		&sdkmcp.StreamableHTTPOptions{
			Stateless:                  true,
			JSONResponse:               true,
			DisableLocalhostProtection: true,
		},
	)
}

func (b *mcpBackend) result(v any, err error) (*sdkmcp.CallToolResult, mcpResult, error) {
	if err != nil {
		msg := err.Error()
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: "操作失败: " + msg}},
			IsError: true,
		}, mcpResult{Text: msg}, nil
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		msg := "序列化结果失败: " + err.Error()
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: msg}},
			IsError: true,
		}, mcpResult{Text: msg}, nil
	}
	text := string(data)
	return &sdkmcp.CallToolResult{
		Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: text}},
	}, mcpResult{Text: text}, nil
}

// findCheck 按 code（UUID）或 slug 定位检查项，并校验它属于当前项目。
func (b *mcpBackend) findCheck(ctx context.Context, key string) (*engine.Check, *store.Project, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, nil, errors.New("code 必填")
	}
	project, err := b.db.Project(ctx)
	if err != nil {
		return nil, nil, err
	}
	c, err := b.db.CheckByCode(ctx, key)
	if err == nil {
		if c.ProjectID != project.ID {
			return nil, nil, fmt.Errorf("检查项不存在: %s", key)
		}
		return c, project, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, nil, err
	}
	c, err = b.db.CheckBySlugStrict(ctx, project.ID, key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil, fmt.Errorf("检查项不存在: %s", key)
		}
		if errors.Is(err, store.ErrNotUnique) {
			return nil, nil, fmt.Errorf("slug %q 对应多个检查项，请改用 code（UUID）", key)
		}
		return nil, nil, err
	}
	return c, project, nil
}

// displayText 把派生状态转成状态接口的纯文本（与 /front/checks/{code}/status 一致）。
func (b *mcpBackend) displayText(c *engine.Check) (string, error) {
	display, err := engine.StatusOf(c, time.Now().UTC(), b.db.Sched, false)
	if err != nil {
		return "", err
	}
	switch display {
	case engine.DisplayDown:
		return "Down", nil
	case engine.DisplayGrace:
		return "Late", nil
	case engine.DisplayNew:
		return "New", nil
	case engine.DisplayPaused:
		return "Paused", nil
	default:
		return "Up", nil
	}
}
