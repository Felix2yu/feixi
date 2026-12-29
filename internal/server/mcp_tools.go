package server

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Felix2yu/feixi/internal/cronex"
	"github.com/Felix2yu/feixi/internal/engine"
	"github.com/Felix2yu/feixi/internal/format"
	"github.com/Felix2yu/feixi/internal/store"
	"github.com/Felix2yu/feixi/internal/tzutil"
)

// checkIn 是 check_create / check_update 的入参，字段与 REST 的 spec 一致；
// 全部用指针 + omitempty，未传的字段保持原值（更新）或取默认值（创建）。
type checkIn struct {
	Code              string   `json:"code,omitempty" jsonschema:"检查项 UUID（code）或 slug；check_update 等写工具必填"`
	Name              *string  `json:"name,omitempty" jsonschema:"名称"`
	Slug              *string  `json:"slug,omitempty" jsonschema:"短标识，仅小写字母、数字、-、_、/"`
	Tags              *string  `json:"tags,omitempty" jsonschema:"标签，空格分隔"`
	Desc              *string  `json:"desc,omitempty" jsonschema:"说明"`
	Timeout           *int     `json:"timeout,omitempty" jsonschema:"固定间隔检查的超时秒数（60~31536000）；传入即切换为间隔检查"`
	Grace             *int     `json:"grace,omitempty" jsonschema:"宽限秒数（60~31536000），超时后再等这么久才判宕机"`
	Schedule          *string  `json:"schedule,omitempty" jsonschema:"cron 表达式（5 段）；传入即切换为 cron 检查"`
	TZ                *string  `json:"tz,omitempty" jsonschema:"调度时区，如 Asia/Shanghai"`
	Channels          *string  `json:"channels,omitempty" jsonschema:"通知渠道 code，逗号分隔；* 表示全部；空串表示不通知；缺省沿用全部"`
	Unique            []string `json:"unique,omitempty" jsonschema:"仅 check_create：命中这些字段（name/slug/tags/timeout/grace）的已有检查项时转为更新"`
	Methods           *string  `json:"methods,omitempty" jsonschema:"允许的 ping 方法：空串或 POST"`
	ManualResume      *bool    `json:"manual_resume,omitempty" jsonschema:"宕机后是否需手动恢复"`
	StartKW           *string  `json:"start_kw,omitempty" jsonschema:"开始信号关键词（逗号分隔）"`
	SuccessKW         *string  `json:"success_kw,omitempty" jsonschema:"成功信号关键词"`
	FailureKW         *string  `json:"failure_kw,omitempty" jsonschema:"失败信号关键词"`
	FilterHTTPBody    *bool    `json:"filter_http_body,omitempty" jsonschema:"是否按关键词过滤 HTTP body 判定信号"`
	FilterDefaultFail *bool    `json:"filter_default_fail,omitempty" jsonschema:"body 未命中任何关键词时是否按失败处理"`
	FailureTolerance  *int     `json:"failure_tolerance,omitempty" jsonschema:"失败容忍次数（0~100），连续失败达到该次数才翻转"`
}

func (in checkIn) toSpec() *spec {
	sp := &spec{
		Name: in.Name, Slug: in.Slug, Tags: in.Tags, Desc: in.Desc,
		Timeout: in.Timeout, Grace: in.Grace, Schedule: in.Schedule, TZ: in.TZ,
		Channels: in.Channels, Methods: in.Methods, ManualResume: in.ManualResume,
		StartKW: in.StartKW, SuccessKW: in.SuccessKW, FailureKW: in.FailureKW,
		FilterHTTPBody: in.FilterHTTPBody, FilterDefaultFail: in.FilterDefaultFail,
		FailureTolerance: in.FailureTolerance,
	}
	if len(in.Unique) > 0 {
		u := in.Unique
		sp.Unique = &u
	}
	return sp
}

func (b *mcpBackend) createFromSpec(ctx context.Context, in checkIn) (CheckDict, error) {
	project, err := b.db.Project(ctx)
	if err != nil {
		return CheckDict{}, err
	}
	s := in.toSpec()
	if err := s.validate(); err != nil {
		return CheckDict{}, err
	}
	channelIDs, explicit, err := b.api.resolveChannelIDs(ctx, project.ID, s.Channels)
	if err != nil {
		return CheckDict{}, err
	}
	if !explicit {
		channelIDs, _ = b.db.AllChannelIDs(ctx, project.ID)
	}
	existing, err := b.api.lookupByUnique(ctx, project.ID, s)
	if err != nil {
		return CheckDict{}, err
	}
	if existing != nil {
		if err := b.api.applySpec(ctx, existing, s, 3, project); err != nil {
			return CheckDict{}, err
		}
		if explicit {
			if err := b.db.SetCheckChannels(ctx, existing.ID, channelIDs); err != nil {
				return CheckDict{}, err
			}
		}
		return b.api.checkDict(ctx, existing, 3, project)
	}

	kind := engine.KindSimple
	if s.Schedule != nil {
		kind = engine.KindCron
	}
	timeout, grace := engine.DefaultTimeout, engine.DefaultGrace
	if s.Timeout != nil {
		timeout = time.Duration(*s.Timeout) * time.Second
	}
	if s.Grace != nil {
		grace = time.Duration(*s.Grace) * time.Second
	}
	schedule := ""
	if s.Schedule != nil {
		schedule = strings.TrimSpace(*s.Schedule)
	}
	tz := "UTC"
	if s.TZ != nil {
		tz = *s.TZ
	}
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	tags := str(s.Tags)
	if tags != "" {
		tags = strings.Join(strings.Fields(tags), " ")
	}
	c, err := b.db.CreateCheck(ctx, &store.NewCheck{
		ProjectID:     project.ID,
		Name:          str(s.Name),
		Slug:          str(s.Slug),
		Tags:          tags,
		Desc:          str(s.Desc),
		Kind:          kind,
		Timeout:       timeout,
		Grace:         grace,
		Schedule:      schedule,
		TZ:            tz,
		Methods:       str(s.Methods),
		ManualResum:   s.ManualResume != nil && *s.ManualResume,
		FilterHTTP:    s.FilterHTTPBody != nil && *s.FilterHTTPBody,
		FilterFail:    s.FilterDefaultFail != nil && *s.FilterDefaultFail,
		StartKW:       str(s.StartKW),
		SuccessKW:     str(s.SuccessKW),
		FailureKW:     str(s.FailureKW),
		FailTolerance: 0,
		ChannelIDs:    channelIDs,
	})
	if err != nil {
		return CheckDict{}, err
	}
	return b.api.checkDict(ctx, c, 3, project)
}

func (b *mcpBackend) updateFromSpec(ctx context.Context, in checkIn) (CheckDict, error) {
	c, project, err := b.findCheck(ctx, in.Code)
	if err != nil {
		return CheckDict{}, err
	}
	s := in.toSpec()
	if err := s.validate(); err != nil {
		return CheckDict{}, err
	}
	before := *c
	if err := b.api.applySpec(ctx, c, s, 3, project); err != nil {
		return CheckDict{}, err
	}
	channelIDs, explicit, err := b.api.resolveChannelIDs(ctx, project.ID, s.Channels)
	if err != nil {
		// 与 REST 行为一致：渠道非法时回滚检查项，保持不变。
		*c = before
		_ = b.db.UpdateCheck(ctx, c)
		return CheckDict{}, err
	}
	if explicit {
		if err := b.db.SetCheckChannels(ctx, c.ID, channelIDs); err != nil {
			return CheckDict{}, err
		}
	}
	return b.api.checkDict(ctx, c, 3, project)
}

func (b *mcpBackend) registerMCPTools(s *sdkmcp.Server) {
	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "checks_list",
		Description: "列出检查项（状态、下次到期、最后 ping、标签、通知渠道等），支持按标签/slug 过滤与排序",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Tag     []string `json:"tag,omitempty" jsonschema:"按标签过滤（需同时具备全部标签）"`
		Slug    string   `json:"slug,omitempty" jsonschema:"按 slug 过滤"`
		OrderBy string   `json:"orderby,omitempty" jsonschema:"排序字段，如 name、-name、last_ping、-n_pings；横杠前缀表示倒序"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		project, err := b.db.Project(ctx)
		if err != nil {
			return b.result(nil, err)
		}
		filter := store.CheckFilter{Tags: in.Tag}
		if strings.TrimSpace(in.Slug) != "" {
			filter.Slugs = []string{strings.TrimSpace(in.Slug)}
		}
		if in.OrderBy != "" {
			if !store.ValidOrderBy(in.OrderBy) {
				return b.result(nil, fmt.Errorf("orderby 只能是 %s，横杠前缀表示倒序", strings.Join(store.OrderBys, "、")))
			}
			filter.OrderBy = in.OrderBy
		}
		checks, err := b.db.ListChecks(ctx, project.ID, filter)
		if err != nil {
			return b.result(nil, err)
		}
		out := make([]CheckDict, 0, len(checks))
		for _, c := range checks {
			if len(in.Tag) > 0 && !hasAllTags(c.Tags, in.Tag) {
				continue
			}
			d, err := b.api.checkDict(ctx, c, 3, project)
			if err != nil {
				return b.result(nil, err)
			}
			out = append(out, d)
		}
		return b.result(map[string]any{"checks": out}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "check_get",
		Description: "读取单个检查项的完整配置、状态、徽章与 ping 地址（按 UUID code 或 slug 定位）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code string `json:"code" jsonschema:"检查项 UUID（code）或 slug"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, project, err := b.findCheck(ctx, in.Code)
		if err != nil {
			return b.result(nil, err)
		}
		d, err := b.api.checkDict(ctx, c, 3, project)
		return b.result(d, err)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "check_pings",
		Description: "查询检查项的 ping 历史（最新在前，含类型、退出码、耗时、rid）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code  string `json:"code" jsonschema:"检查项 UUID（code）或 slug"`
		Limit int    `json:"limit,omitempty" jsonschema:"返回条数，缺省取服务配置的 PingLogLimit，上限 1000"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, _, err := b.findCheck(ctx, in.Code)
		if err != nil {
			return b.result(nil, err)
		}
		limit := in.Limit
		if limit <= 0 {
			limit = b.cfg.PingLogLimit
		}
		if limit > 1000 {
			limit = 1000
		}
		pings, err := b.db.ListPings(ctx, c.ID, limit)
		if err != nil {
			return b.result(nil, err)
		}
		out := make([]pingDict, 0, len(pings))
		for _, p := range pings {
			d := pingDict{
				Type: p.Kind, Date: format.ISODateTime(p.Created), N: p.N,
				Scheme: p.Scheme, RemoteAddr: p.RemoteAddr, Method: p.Method, UA: p.UA,
				Rid: p.Rid, ExitStatus: p.ExitStatus,
			}
			if d.Type == "" {
				d.Type = "success"
			}
			if len(p.Body) > 0 {
				u := fmt.Sprintf("%s/api/v3/checks/%s/pings/%d/body", b.cfg.SiteRoot, c.Code, p.N)
				d.BodyURL = &u
			}
			if p.Duration != nil {
				secs := math.Round(p.Duration.Seconds()*100) / 100
				d.Duration = &secs
			}
			out = append(out, d)
		}
		return b.result(map[string]any{"pings": out}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "check_create",
		Description: "新建检查项（定时任务/守护进程的心跳）。间隔型传 timeout（秒），cron 型传 schedule（5 段 cron）与 tz；" +
			"channels 缺省沿用全部渠道；传 unique 时命中已有检查项则转为更新。创建后可把返回的 ping_url 配给任务",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in checkIn) (*sdkmcp.CallToolResult, mcpResult, error) {
		d, err := b.createFromSpec(ctx, in)
		return b.result(d, err)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "check_update",
		Description: "修改检查项（需给 code；只传要改的字段，未传字段保持原值）。" +
			"传 timeout 会切到间隔检查，传 schedule 会切到 cron 检查",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in checkIn) (*sdkmcp.CallToolResult, mcpResult, error) {
		d, err := b.updateFromSpec(ctx, in)
		return b.result(d, err)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "check_pause",
		Description: "暂停检查项的告警（幂等；暂停后不再因超时告警，但仍可记录 ping）",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code string `json:"code" jsonschema:"检查项 UUID（code）或 slug"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, project, err := b.findCheck(ctx, in.Code)
		if err != nil {
			return b.result(nil, err)
		}
		if c.Status != engine.StatusPaused {
			updated, _, err := b.db.Pause(ctx, c.ID)
			if err != nil {
				return b.result(nil, err)
			}
			c = updated
		}
		d, err := b.api.checkDict(ctx, c, 3, project)
		return b.result(d, err)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "check_resume",
		Description: "恢复已暂停的检查项；未暂停时返回错误",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code string `json:"code" jsonschema:"检查项 UUID（code）或 slug"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, project, err := b.findCheck(ctx, in.Code)
		if err != nil {
			return b.result(nil, err)
		}
		if c.Status != engine.StatusPaused {
			return b.result(nil, errors.New("检查项未暂停"))
		}
		updated, _, err := b.db.Resume(ctx, c.ID)
		if err != nil {
			return b.result(nil, err)
		}
		d, err := b.api.checkDict(ctx, updated, 3, project)
		return b.result(d, err)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "check_events",
		Description: "检查项事件时间线：合并 pings、状态翻转（flip）与通知投递记录，按时间倒序",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code string `json:"code" jsonschema:"检查项 UUID（code）或 slug"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, _, err := b.findCheck(ctx, in.Code)
		if err != nil {
			return b.result(nil, err)
		}
		events, err := b.checkEvents(ctx, c)
		if err != nil {
			return b.result(nil, err)
		}
		return b.result(map[string]any{"events": events}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "downtime_stats",
		Description: "检查项的月度可用率与宕机统计（按月返回宕机秒数、次数、可用率）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code   string `json:"code" jsonschema:"检查项 UUID（code）或 slug"`
		Months int    `json:"months,omitempty" jsonschema:"统计月数（1~12），缺省 6"`
		TZ     string `json:"tz,omitempty" jsonschema:"展示时区，缺省 UTC"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, _, err := b.findCheck(ctx, in.Code)
		if err != nil {
			return b.result(nil, err)
		}
		months := in.Months
		if months <= 0 || months > 12 {
			months = 6
		}
		tz := in.TZ
		if tz == "" {
			tz = "UTC"
		}
		loc, err := tzutil.Load(tz)
		if err != nil {
			return b.result(nil, errors.New("未知的时区"))
		}
		records, err := b.db.Downtimes(ctx, c, months, tz, time.Now().UTC())
		if err != nil {
			return b.result(nil, err)
		}
		out := make([]map[string]any, 0, len(records))
		for _, rec := range records {
			out = append(out, map[string]any{
				"boundary": rec.Boundary.In(loc).Format("2006-01-02"),
				"seconds":  int(rec.Duration.Seconds()),
				"count":    rec.Count,
				"uptime":   rec.Uptime(loc),
				"no_data":  rec.NoData,
			})
		}
		return b.result(map[string]any{"downtimes": out, "tz": tz}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "notifications_list",
		Description: "通知投递记录（最新在前）：检查项、渠道、状态与失败原因",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Limit int `json:"limit,omitempty" jsonschema:"返回条数，缺省 50，上限 500"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		limit := in.Limit
		if limit <= 0 {
			limit = 50
		}
		if limit > 500 {
			limit = 500
		}
		rows, err := b.db.Notifications(ctx, limit)
		if err != nil {
			return b.result(nil, err)
		}
		out := make([]map[string]any, 0, len(rows))
		for _, n := range rows {
			created := n.Created
			out = append(out, map[string]any{
				"code": n.Code, "created": isoTime(&created),
				"check_name": n.CheckName, "channel_name": n.ChannelName,
				"status": string(n.CheckStatus), "error": n.Error,
			})
		}
		return b.result(map[string]any{"notifications": out}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "notification_retry",
		Description: "通过原渠道重发一条失败的通知记录（传入通知记录 code）",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Code string `json:"code" jsonschema:"通知记录 code"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		if b.resender == nil {
			return b.result(nil, errors.New("通知器未就绪"))
		}
		n, err := b.db.NotificationByCode(ctx, in.Code)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return b.result(nil, errors.New("通知记录不存在"))
			}
			return b.result(nil, err)
		}
		if err := b.resender.RetryNotification(ctx, n); err != nil {
			return b.result(nil, errors.New(errTextForUI(err)))
		}
		return b.result(map[string]any{"ok": true, "code": n.Code, "check_name": n.CheckName, "channel_name": n.ChannelName}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "schedule_preview",
		Description: "按 cron 表达式与时区预览接下来的触发时刻（用于创建或修改检查项前确认语义）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Schedule string `json:"schedule" jsonschema:"5 段 cron 表达式"`
		TZ       string `json:"tz,omitempty" jsonschema:"时区，缺省 UTC"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		if err := cronex.Validate(in.Schedule); err != nil {
			return b.result(nil, err)
		}
		tz := in.TZ
		if tz == "" {
			tz = "UTC"
		}
		loc, err := tzutil.Load(tz)
		if err != nil {
			return b.result(nil, errors.New("未知的时区"))
		}
		after := time.Now().UTC()
		out := make([]string, 0, 3)
		for i := 0; i < 3; i++ {
			next, ok, err := cronex.Scheduler{}.Next(in.Schedule, tz, after)
			if err != nil || !ok {
				break
			}
			out = append(out, next.In(loc).Format("2006-01-02 15:04:05 MST"))
			after = next
		}
		return b.result(map[string]any{"next": out, "tz": tz}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "ping_report",
		Description: "为指定检查项上报一次信号（success / fail / start / log，缺省 success），等价于调用该检查项的 ping URL；" +
			"用于任务执行方直接汇报心跳与结果。body 会按检查项的关键词规则留档（本工具按 action 显式生效）",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		Check      string `json:"check" jsonschema:"检查项 UUID（code）或 slug"`
		Action     string `json:"action,omitempty" jsonschema:"信号类型：success、fail、start、log，缺省 success"`
		Body       string `json:"body,omitempty" jsonschema:"附带日志/输出内容（会存入 ping 正文）"`
		Rid        string `json:"rid,omitempty" jsonschema:"运行实例 ID（UUID，可选，用于关联同一任务多次运行）"`
		ExitStatus *int64 `json:"exit_status,omitempty" jsonschema:"退出码（可选，>0 时记录为失败信号）"`
	}) (*sdkmcp.CallToolResult, mcpResult, error) {
		c, project, err := b.findCheck(ctx, in.Check)
		if err != nil {
			return b.result(nil, err)
		}
		var action engine.Action
		switch strings.ToLower(strings.TrimSpace(in.Action)) {
		case "", "success":
			action = engine.ActionSuccess
		case "fail":
			action = engine.ActionFail
		case "start":
			action = engine.ActionStart
		case "log":
			action = engine.ActionLog
		default:
			return b.result(nil, fmt.Errorf("不支持的 action: %q（可取 success / fail / start / log）", in.Action))
		}
		if in.ExitStatus != nil && *in.ExitStatus > 0 {
			action = engine.ActionFail
		}
		var rid *string
		if strings.TrimSpace(in.Rid) != "" {
			v := strings.TrimSpace(in.Rid)
			rid = &v
		}
		updated, flip, n, prune, err := b.db.RecordPing(ctx, c.ID, action, store.PingInput{
			Scheme: "mcp", RemoteAddr: "mcp", Method: "MCP", UA: "feixi-mcp",
			Body: []byte(in.Body), ExitStatus: in.ExitStatus, Rid: rid,
		})
		if err != nil {
			return b.result(nil, err)
		}
		if prune && b.onPrune != nil {
			b.onPrune(c.ID)
		}
		d, err := b.api.checkDict(ctx, updated, 3, project)
		if err != nil {
			return b.result(nil, err)
		}
		resp := map[string]any{"ok": true, "action": string(action), "n": n, "check": d}
		if flip != nil {
			resp["flip"] = map[string]any{
				"at":         format.ISOString(&flip.Created),
				"old_status": string(flip.OldStatus),
				"new_status": string(flip.NewStatus),
				"reason":     string(flip.Reason),
				"up":         flip.NewStatus == engine.StatusUp,
			}
		}
		return b.result(resp, nil)
	})
}

// checkEvents 合并 pings、状态翻转与通知记录（与 /front/checks/{code}/events 同口径）。
func (b *mcpBackend) checkEvents(ctx context.Context, c *engine.Check) ([]map[string]any, error) {
	const (
		pingLimit = 100
		maxRows   = 300
		lookback  = 30 * 24 * time.Hour
	)
	now := time.Now().UTC()
	pings, err := b.db.ListPings(ctx, c.ID, pingLimit)
	if err != nil {
		return nil, err
	}
	since := now.Add(-lookback)
	if len(pings) > 0 {
		if oldest := pings[len(pings)-1].Created; oldest.Before(since) {
			since = oldest
		}
	}
	flips, err := b.db.Flips(ctx, c.ID, &since, nil)
	if err != nil {
		return nil, err
	}
	notifs, err := b.db.NotificationsForCheck(ctx, c.ID, since, pingLimit)
	if err != nil {
		return nil, err
	}
	rows := make([]streamEvent, 0, len(pings)+len(flips)+len(notifs))
	for _, p := range pings {
		kind := p.Kind
		if kind == "" {
			kind = "success"
		}
		row := map[string]any{
			"type": "ping", "date": format.ISODateTime(p.Created),
			"n": p.N, "kind": kind, "rid": p.Rid,
		}
		if p.ExitStatus != nil {
			row["exit_status"] = *p.ExitStatus
		}
		if p.Duration != nil {
			row["duration"] = math.Round(p.Duration.Seconds()*100) / 100
		}
		rows = append(rows, streamEvent{at: p.Created, doc: row})
	}
	for _, f := range flips {
		row := map[string]any{
			"type": "flip", "date": format.ISOString(&f.Timestamp),
			"up": f.Up, "old_status": string(f.OldStatus), "new_status": string(f.NewStatus),
		}
		if f.Reason != engine.ReasonNone {
			row["reason"] = string(f.Reason)
		}
		rows = append(rows, streamEvent{at: f.Timestamp, doc: row})
	}
	for _, n := range notifs {
		created := n.Created
		rows = append(rows, streamEvent{at: created, doc: map[string]any{
			"type": "notification", "date": format.ISOString(&created),
			"code": n.Code, "channel": n.ChannelName,
			"status": string(n.CheckStatus), "error": n.Error,
		}})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].at.After(rows[j].at) })
	if len(rows) > maxRows {
		rows = rows[:maxRows]
	}
	out := make([]map[string]any, 0, len(rows))
	for _, e := range rows {
		out = append(out, e.doc)
	}
	return out, nil
}
