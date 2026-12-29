package server

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Felix2yu/feixi/internal/engine"
	"github.com/Felix2yu/feixi/internal/format"
	"github.com/Felix2yu/feixi/internal/store"
)

// registerMCPResources 暴露全局状态摘要与单个检查项的纯文本状态。
func (b *mcpBackend) registerMCPResources(s *sdkmcp.Server) {
	s.AddResource(&sdkmcp.Resource{
		URI:         "feixi://status",
		Name:        "status",
		Title:       "全局状态",
		Description: "全部检查项的当前状态、最后 ping、下次到期与各状态计数",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		summary, err := b.statusSummary(ctx)
		if err != nil {
			return nil, err
		}
		return mcpJSONResource(req.Params.URI, summary)
	})

	s.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "feixi://check/{code}/status",
		Name:        "check_status",
		Title:       "检查项状态",
		Description: "指定检查项（code 或 slug）的纯文本状态：Up / Late / Down / New / Paused",
		MIMEType:    "text/plain",
	}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		rest := strings.TrimPrefix(req.Params.URI, "feixi://check/")
		key := strings.TrimSuffix(rest, "/status")
		if key == "" || strings.Contains(key, "/") {
			return nil, sdkmcp.ResourceNotFoundError(req.Params.URI)
		}
		c, _, err := b.findCheck(ctx, key)
		if err != nil {
			return nil, sdkmcp.ResourceNotFoundError(req.Params.URI)
		}
		text, err := b.displayText(c)
		if err != nil {
			return nil, err
		}
		return &sdkmcp.ReadResourceResult{
			Contents: []*sdkmcp.ResourceContents{{
				URI: req.Params.URI, MIMEType: "text/plain", Text: text,
			}},
		}, nil
	})
}

// statusSummary 汇总各检查项的派生状态，口径与 /front/status 一致。
func (b *mcpBackend) statusSummary(ctx context.Context) (map[string]any, error) {
	project, err := b.db.Project(ctx)
	if err != nil {
		return nil, err
	}
	checks, err := b.db.ListChecks(ctx, project.ID, store.CheckFilter{})
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	rows := make([]map[string]any, 0, len(checks))
	counts := map[string]int{
		"up": 0, "grace": 0, "down": 0, "new": 0, "paused": 0,
	}
	for _, c := range checks {
		display, err := engine.StatusOf(c, now, b.db.Sched, false)
		if err != nil {
			return nil, err
		}
		status := string(display)
		if _, ok := counts[status]; ok {
			counts[status]++
		}
		row := map[string]any{
			"code":      c.Code,
			"name":      c.Name,
			"slug":      c.Slug,
			"tags":      c.Tags,
			"status":    status,
			"started":   c.LastStart != nil,
			"last_ping": format.ISOString(c.LastPing),
		}
		if gs, ok, err := engine.GraceStart(c, b.db.Sched, true); err == nil && ok {
			row["next_ping"] = format.ISOString(&gs)
		}
		rows = append(rows, row)
	}
	return map[string]any{
		"project": project.Name,
		"counts":  counts,
		"checks":  rows,
	}, nil
}

func mcpJSONResource(uri string, v any) (*sdkmcp.ReadResourceResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return &sdkmcp.ReadResourceResult{
		Contents: []*sdkmcp.ResourceContents{{
			URI: uri, MIMEType: "application/json", Text: string(data),
		}},
	}, nil
}
