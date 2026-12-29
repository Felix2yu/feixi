package server

import (
	"context"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerMCPPrompts 提供两个工作流提示词：按任务周期创建检查项、宕机事件排查。
func (b *mcpBackend) registerMCPPrompts(s *sdkmcp.Server) {
	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "create_check_for_job",
		Title:       "为周期任务创建检查项",
		Description: "根据任务的执行周期与最长耗时，生成检查项的 timeout/grace/schedule 配置并创建",
	}, func(_ context.Context, _ *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		return mcpPromptResult("为周期任务创建检查项", `请先询问（或从上下文确认）任务的执行周期与最长耗时，然后：
1. 用 schedule_preview 验证 cron 表达式（若用户给出固定时刻），或把周期换算成 timeout 秒数（周期 + 余量）；
2. 给出建议配置：name、tags、间隔型 timeout 或 cron 型 schedule+tz、grace（超时后额外宽限，建议 10%~20%）、
   failure_tolerance（允许的连续失败次数）、是否启用 manual_resume；
3. 向用户确认后再调用 check_create 创建，并把返回的 ping_url 交给任务脚本使用；
   若任务由本会话执行，也可直接用 ping_report（start / success / fail / log）上报信号。`)
	})

	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "incident_triage",
		Title:       "宕机事件排查",
		Description: "针对宕机或延迟的检查项，结合状态、事件时间线、ping 记录与通知记录给出原因与处置",
	}, func(_ context.Context, _ *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		return mcpPromptResult("排查宕机 / 延迟检查项", `请先调用 checks_list 找出 status 为 down 或 grace 的检查项（也可直接读取资源 feixi://status）。
对每个异常检查项按以下顺序排查：
1. check_get 查看超时/宽限/cron/失败容忍与最近一次 ping 时间；
2. check_events 读取事件时间线（ping 信号、状态翻转、通知投递），check_pings 查看最近 ping 的退出码与耗时；
3. 必要时用 downtime_stats 看月度宕机规律，用 notifications_list 确认告警是否送达及失败原因（可 notification_retry 重发）；
4. 给出原因判断（任务未跑 / 超时 / 关键词过滤误判 / 宽限过紧 / 通知渠道故障）与修复建议；
   只有用户确认后才执行 check_update、check_pause / check_resume 或 notification_retry。`)
	})
}

func mcpPromptResult(desc, text string) (*sdkmcp.GetPromptResult, error) {
	return &sdkmcp.GetPromptResult{
		Description: desc,
		Messages: []*sdkmcp.PromptMessage{{
			Role:    "user",
			Content: &sdkmcp.TextContent{Text: text},
		}},
	}, nil
}
