package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Felix2yu/feixi/internal/config"
	"github.com/Felix2yu/feixi/internal/daemon"
	"github.com/Felix2yu/feixi/internal/store"
)

// 本文件走真实 MCP 协议栈（内存传输 + tools/list / tools/call / resources / prompts），
// 锁住对外工具清单与读写语义。

var wantMCPTools = []string{
	"checks_list", "check_get", "check_pings", "check_create", "check_update",
	"check_pause", "check_resume", "check_events", "downtime_stats",
	"notifications_list", "notification_retry", "schedule_preview", "ping_report",
}

func newTestMCPBackend(t *testing.T) (*testServer, *mcpBackend) {
	t.Helper()
	ts := newTestServer(t)
	api := &apiHandler{db: ts.db, cfg: ts.cfg}
	front := &frontHandler{db: ts.db, cfg: ts.cfg}
	return ts, &mcpBackend{db: ts.db, cfg: ts.cfg, api: api, front: front}
}

func connectMCP(t *testing.T, b *mcpBackend) *sdkmcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientT, serverT := sdkmcp.NewInMemoryTransports()
	ss, err := newMCPServer(b).Connect(ctx, serverT, nil)
	if err != nil {
		t.Fatalf("服务端连接失败: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	c := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "feixi-test", Version: "0.0.1"}, nil)
	cs, err := c.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callMCPTool(t *testing.T, cs *sdkmcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdkmcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("调用 %s 失败: %v", name, err)
	}
	var text string
	if len(res.Content) > 0 {
		if tc, ok := res.Content[0].(*sdkmcp.TextContent); ok {
			text = tc.Text
		}
	}
	return text, res.IsError
}

func TestMCPToolList(t *testing.T) {
	_, b := newTestMCPBackend(t)
	cs := connectMCP(t, b)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list 失败: %v", err)
	}
	got := map[string]bool{}
	for _, tool := range res.Tools {
		got[tool.Name] = true
	}
	if len(got) != len(wantMCPTools) {
		t.Errorf("工具数量 = %d，期望 %d: %v", len(got), len(wantMCPTools), got)
	}
	for _, name := range wantMCPTools {
		if !got[name] {
			t.Errorf("缺少工具 %s", name)
		}
	}
}

func TestMCPCheckLifecycle(t *testing.T) {
	_, b := newTestMCPBackend(t)
	cs := connectMCP(t, b)

	// 1) 创建检查项
	text, isErr := callMCPTool(t, cs, "check_create", map[string]any{
		"name": "备份任务", "slug": "backup", "tags": "prod", "timeout": 3600, "grace": 60,
	})
	if isErr {
		t.Fatalf("check_create 报错: %s", text)
	}
	var created CheckDict
	if err := json.Unmarshal([]byte(text), &created); err != nil {
		t.Fatalf("check_create 输出不是合法 JSON: %v\n%s", err, text)
	}
	if created.UUID == "" || created.Name != "备份任务" || created.Slug != "backup" {
		t.Fatalf("check_create 返回异常: %+v", created)
	}
	if created.Status != "new" {
		t.Errorf("新建检查项状态应为 new，实际 %s", created.Status)
	}
	if created.Timeout == nil || *created.Timeout != 3600 {
		t.Errorf("timeout 应为 3600: %+v", created.Timeout)
	}

	// 2) 列表与详情（code / slug 两种定位方式）
	text, isErr = callMCPTool(t, cs, "checks_list", map[string]any{"tag": []string{"prod"}})
	if isErr {
		t.Fatalf("checks_list 报错: %s", text)
	}
	var listed struct {
		Checks []CheckDict `json:"checks"`
	}
	if err := json.Unmarshal([]byte(text), &listed); err != nil || len(listed.Checks) != 1 {
		t.Fatalf("checks_list 应返回 1 个检查项: %v\n%s", err, text)
	}
	if text, isErr = callMCPTool(t, cs, "check_get", map[string]any{"code": "backup"}); isErr || !strings.Contains(text, created.UUID) {
		t.Errorf("按 slug 读取检查项失败: isErr=%v text=%s", isErr, text)
	}
	if text, isErr = callMCPTool(t, cs, "check_get", map[string]any{"code": "no-such-check"}); !isErr {
		t.Errorf("不存在的检查项应报错: %s", text)
	}

	// 3) 修改检查项
	text, isErr = callMCPTool(t, cs, "check_update", map[string]any{"code": created.UUID, "grace": 120})
	if isErr {
		t.Fatalf("check_update 报错: %s", text)
	}
	var updated CheckDict
	if err := json.Unmarshal([]byte(text), &updated); err != nil || updated.Grace != 120 {
		t.Fatalf("grace 应更新为 120: %v\n%s", err, text)
	}
	if updated.Timeout == nil || *updated.Timeout != 3600 {
		t.Errorf("未传字段应保持原值: %+v", updated.Timeout)
	}

	// 4) 调度预览
	text, isErr = callMCPTool(t, cs, "schedule_preview", map[string]any{"schedule": "0 3 * * *", "tz": "Asia/Shanghai"})
	if isErr {
		t.Fatalf("schedule_preview 报错: %s", text)
	}
	var prev struct {
		Next []string `json:"next"`
	}
	if err := json.Unmarshal([]byte(text), &prev); err != nil || len(prev.Next) != 3 {
		t.Fatalf("schedule_preview 应返回 3 个时刻: %v\n%s", err, text)
	}

	// 5) 上报心跳并核对状态与 ping 历史
	text, isErr = callMCPTool(t, cs, "ping_report", map[string]any{"check": "backup", "action": "success", "body": "backup ok"})
	if isErr {
		t.Fatalf("ping_report 报错: %s", text)
	}
	if !strings.Contains(text, `"status": "up"`) {
		t.Errorf("成功上报后状态应为 up: %s", text)
	}
	text, isErr = callMCPTool(t, cs, "ping_report", map[string]any{"check": created.UUID, "action": "fail", "body": "boom"})
	if isErr || !strings.Contains(text, `"action": "fail"`) {
		t.Errorf("失败上报异常: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callMCPTool(t, cs, "check_pings", map[string]any{"code": "backup", "limit": 10})
	if isErr {
		t.Fatalf("check_pings 报错: %s", text)
	}
	var pings struct {
		Pings []map[string]any `json:"pings"`
	}
	if err := json.Unmarshal([]byte(text), &pings); err != nil || len(pings.Pings) != 2 {
		t.Fatalf("应记录 2 条 ping: %v\n%s", err, text)
	}
	if pings.Pings[0]["type"] != "fail" {
		t.Errorf("最新一条应为 fail: %+v", pings.Pings[0])
	}

	// 6) 暂停 / 恢复
	text, isErr = callMCPTool(t, cs, "check_pause", map[string]any{"code": "backup"})
	if isErr || !strings.Contains(text, `"status": "paused"`) {
		t.Errorf("pause 失败: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callMCPTool(t, cs, "check_resume", map[string]any{"code": "backup"})
	if isErr {
		t.Errorf("resume 失败: %s", text)
	}
	if text, isErr = callMCPTool(t, cs, "check_resume", map[string]any{"code": "backup"}); !isErr {
		t.Errorf("未暂停时 resume 应报错: %s", text)
	}

	// 7) 事件时间线、宕机统计与通知列表
	text, isErr = callMCPTool(t, cs, "check_events", map[string]any{"code": "backup"})
	if isErr || !strings.Contains(text, `"type": "ping"`) {
		t.Errorf("check_events 应包含 ping 事件: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callMCPTool(t, cs, "downtime_stats", map[string]any{"code": "backup", "months": 3, "tz": "Asia/Shanghai"})
	if isErr || !strings.Contains(text, `"downtimes"`) {
		t.Errorf("downtime_stats 异常: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callMCPTool(t, cs, "notifications_list", map[string]any{"limit": 10})
	if isErr {
		t.Errorf("notifications_list 报错: %s", text)
	}
}

func TestMCPResourcesAndPrompts(t *testing.T) {
	ts, b := newTestMCPBackend(t)
	cs := connectMCP(t, b)
	ctx := context.Background()

	// 预置一个检查项
	if resp := ts.do(t, "POST", "/api/v3/checks/", map[string]any{
		"name": "定时备份", "slug": "nightly", "timeout": 3600, "grace": 60,
	}); resp.StatusCode != http.StatusCreated {
		t.Fatalf("创建检查项失败: %d", resp.StatusCode)
	}

	res, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("resources/list 失败: %v", err)
	}
	if len(res.Resources) != 1 || res.Resources[0].URI != "feixi://status" {
		t.Errorf("资源清单异常: %+v", res.Resources)
	}
	rr, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "feixi://status"})
	if err != nil {
		t.Fatalf("读取 feixi://status 失败: %v", err)
	}
	if !strings.Contains(rr.Contents[0].Text, `"nightly"`) {
		t.Errorf("状态资源应包含检查项: %s", rr.Contents[0].Text)
	}

	rr, err = cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "feixi://check/nightly/status"})
	if err != nil {
		t.Fatalf("读取检查项状态资源失败: %v", err)
	}
	if text := strings.TrimSpace(rr.Contents[0].Text); text != "New" {
		t.Errorf("新检查项状态文本应为 New，实际 %q", text)
	}
	if _, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "feixi://check/nope/status"}); err == nil {
		t.Error("不存在的检查项状态资源应报错")
	}

	pr, err := cs.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("prompts/list 失败: %v", err)
	}
	names := map[string]bool{}
	for _, p := range pr.Prompts {
		names[p.Name] = true
	}
	for _, want := range []string{"create_check_for_job", "incident_triage"} {
		if !names[want] {
			t.Errorf("缺少提示词 %s", want)
		}
	}
	gp, err := cs.GetPrompt(ctx, &sdkmcp.GetPromptParams{Name: "incident_triage"})
	if err != nil || len(gp.Messages) == 0 || !strings.Contains(gp.Messages[0].Content.(*sdkmcp.TextContent).Text, "check_events") {
		t.Errorf("提示词文案异常: %v %+v", err, gp)
	}
}

func TestMCPRouteAndTokenGuard(t *testing.T) {
	// 无令牌配置：/mcp 可直连，且调用 tools/list 返回 200。
	ts := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "checks_list") {
		t.Fatalf("/mcp tools/list 应 200 并返回工具: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 配置 FEIXI_TOKEN：/api/* 与 /mcp 需令牌，/ping/* 不受影响。
	db, err := store.Open(filepath.Join(t.TempDir(), "tok.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.Sched = nil
	cfg := config.Default()
	cfg.DBPath = db.Path
	cfg.Listen = ":0"
	cfg.SiteRoot = "http://example.test"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	cfg.Token = "secret-token"
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := db.Seed(context.Background(), "test-secret"); err != nil {
		t.Fatal(err)
	}
	srv := New(cfg, db, daemon.New(db, cfg, slog.Default()), nil, nil, nil)
	hit := func(method, path, token string) int {
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		srv.Router.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := hit("GET", "/api/v3/checks/", ""); code != http.StatusUnauthorized {
		t.Errorf("无令牌访问 /api 应 401，实际 %d", code)
	}
	if code := hit("GET", "/api/v3/checks/", "secret-token"); code != http.StatusOK {
		t.Errorf("带令牌访问 /api 应 200，实际 %d", code)
	}
	if code := hit("POST", "/mcp", ""); code != http.StatusUnauthorized {
		t.Errorf("无令牌访问 /mcp 应 401，实际 %d", code)
	}
	if code := hit("POST", "/mcp", "secret-token"); code == http.StatusUnauthorized {
		t.Errorf("带令牌访问 /mcp 不应 401，实际 %d", code)
	}
	if code := hit("GET", "/ping/nope", ""); code == http.StatusUnauthorized {
		t.Errorf("/ping 不应被令牌拦截，实际 %d", code)
	}
}
