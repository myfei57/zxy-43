package console

import (
	"html"
	"strconv"
	"strings"

	"substation/internal/alarm"
	"substation/internal/device"
	"substation/internal/env"
)

func esc(s string) string {
	return html.EscapeString(s)
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func ftoa(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64)
}

// layout wraps a page body in the shared console shell.
func layout(title, active, body string) string {
	return `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<title>` + esc(title) + ` - Substation 辅助设备监控</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;background:#f2f5f7;color:#1f2933}
nav{background:#0b3d5c;color:#fff;padding:10px 24px}
nav a{color:#cfe8f5;margin-right:18px;text-decoration:none}
nav a.active{color:#fff;font-weight:700}
main{padding:24px}
h1{font-size:22px}
h2{font-size:17px;margin-top:22px}
table{border-collapse:collapse;width:100%;background:#fff;margin-top:12px}
th,td{border:1px solid #d6dde3;padding:8px;text-align:left;font-size:14px}
th{background:#eef3f7}
.badge{display:inline-block;padding:2px 8px;border-radius:10px;background:#e2e8ee;font-size:12px}
.ok{background:#d8f3dc;color:#14651f}
.warn{background:#fdeeca;color:#7a4d00}
.crit{background:#f8d7da;color:#9b1c1c}
</style>
</head>
<body>
<nav>` + navLinks(active) + `</nav>
<main>` + body + `</main>
</body>
</html>`
}

func navLinks(active string) string {
	var b strings.Builder
	items := []struct {
		href, label, key string
	}{
		{"/", "总览", "index"},
		{"/env", "环境", "env"},
		{"/devices", "设备", "devices"},
		{"/alarms", "告警", "alarms"},
		{"/patrols", "巡检", "patrols"},
	}
	for _, item := range items {
		cls := ""
		if item.key == active {
			cls = ` class="active"`
		}
		b.WriteString(`<a href="` + item.href + `"` + cls + `>` + item.label + `</a>`)
	}
	return b.String()
}

func table(headers []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString("<table><thead><tr>")
	for _, h := range headers {
		b.WriteString("<th>" + esc(h) + "</th>")
	}
	b.WriteString("</tr></thead><tbody>")
	for _, row := range rows {
		b.WriteString("<tr>")
		for _, cell := range row {
			b.WriteString("<td>" + cell + "</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>")
	return b.String()
}

// IndexPage renders the console landing page.
func (s *Server) IndexPage() string {
	stations := mustStations(s.ns)
	intervals := mustIntervals(s.ns)
	devices, _ := s.devices.List("")
	sensors, _ := s.sensors.List("")
	alarms, _ := s.alarms.List("")
	body := `<h1>变电站辅助设备监控总览</h1>
<p>站区 ` + itoa(len(stations)) + ` 个，间隔 ` + itoa(len(intervals)) + ` 个，辅助设备 ` + itoa(len(devices)) +
		` 台，传感器 ` + itoa(len(sensors)) + ` 路，当前告警 ` + itoa(len(alarms)) + ` 条。</p>`
	return layout("总览", "index", body)
}

// EnvPage renders the environment window console page.
func (s *Server) EnvPage(intervalID string) string {
	windows, err := s.env.Windows(intervalID)
	if err != nil {
		return layout("环境", "env", `<h1>环境</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	rows := make([][]string, 0, len(windows))
	for _, w := range windows {
		rows = append(rows, []string{
			esc(w.IntervalID),
			esc(w.Start.Format("01-02 15:04")),
			esc(w.End.Format("01-02 15:04")),
			esc(itoa(w.SampleCount)),
			esc(ftoa(w.MaxValue)),
			windowBadge(w),
		})
	}
	body := `<h1>环境采样窗口</h1>
<p>当前间隔：` + esc(intervalID) + `</p>` + table(
		[]string{"间隔", "开始", "结束", "样本数", "峰值", "状态"},
		rows,
	)
	return layout("环境", "env", body)
}

func windowBadge(w env.Window) string {
	if w.Closed {
		return `<span class="badge">已闭合</span>`
	}
	return `<span class="badge ok">采集中</span>`
}

// DevicesPage renders the auxiliary device console page.
func (s *Server) DevicesPage(intervalID string) string {
	devices, err := s.devices.List(intervalID)
	if err != nil {
		return layout("设备", "devices", `<h1>设备</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	rows := make([][]string, 0, len(devices))
	for _, d := range devices {
		rows = append(rows, []string{
			esc(d.Name),
			esc(d.IntervalID),
			esc(string(d.Kind)),
			stateBadge(d),
			runBadge(d.Running),
		})
	}
	body := `<h1>辅助设备</h1>` + table(
		[]string{"名称", "间隔", "类型", "状态", "运行"},
		rows,
	)
	return layout("设备", "devices", body)
}

func stateBadge(d device.Device) string {
	switch d.State {
	case device.StateFault:
		return `<span class="badge crit">故障</span>`
	case device.StateMaintenance:
		return `<span class="badge warn">检修</span>`
	default:
		return `<span class="badge ok">正常</span>`
	}
}

func runBadge(running bool) string {
	if running {
		return `<span class="badge ok">运行</span>`
	}
	return `<span class="badge">停止</span>`
}

// AlarmsPage renders the alarm console page.
func (s *Server) AlarmsPage(intervalID string) string {
	alarms, err := s.alarms.List(intervalID)
	if err != nil {
		return layout("告警", "alarms", `<h1>告警</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	rows := make([][]string, 0, len(alarms))
	for _, a := range alarms {
		rows = append(rows, []string{
			esc(a.IntervalID),
			esc(a.SensorID),
			esc(ftoa(a.Value)),
			esc(a.RaisedAt.Format("01-02 15:04:05")),
			alarmBadge(a.State),
		})
	}
	body := `<h1>告警台账</h1>` + table(
		[]string{"间隔", "传感器", "数值", "触发时间", "状态"},
		rows,
	)
	return layout("告警", "alarms", body)
}

func alarmBadge(state alarm.AlarmState) string {
	switch state {
	case alarm.StateOpen:
		return `<span class="badge crit">未处理</span>`
	case alarm.StateEscalated:
		return `<span class="badge crit">已升级</span>`
	case alarm.StateConfirmed:
		return `<span class="badge warn">已确认</span>`
	default:
		return `<span class="badge ok">已清除</span>`
	}
}

// PatrolsPage renders the patrol console page.
func (s *Server) PatrolsPage(intervalID string) string {
	rounds, err := s.patrols.Patrols()
	if err != nil {
		return layout("巡检", "patrols", `<h1>巡检</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	records, err := s.patrols.List(intervalID)
	if err != nil {
		return layout("巡检", "patrols", `<h1>巡检</h1><p>读取失败：`+esc(err.Error())+`</p>`)
	}
	roundRows := make([][]string, 0, len(rounds))
	for _, p := range rounds {
		roundRows = append(roundRows, []string{
			esc(p.ID),
			esc(p.IntervalID),
			esc(p.StartedAt.Format("01-02 15:04")),
			esc(p.Status),
		})
	}
	recRows := make([][]string, 0, len(records))
	for _, r := range records {
		recRows = append(recRows, []string{
			esc(r.PatrolID),
			esc(r.DeviceID),
			esc(r.Result),
			esc(r.At.Format("01-02 15:04:05")),
			replayBadge(r.Replayed),
		})
	}
	body := `<h1>巡检记录</h1>
<h2>巡检轮次</h2>` + table(
		[]string{"轮次", "间隔", "开始", "状态"},
		roundRows,
	) + `<h2>巡检发现</h2>` + table(
		[]string{"轮次", "设备", "结论", "时间", "重放"},
		recRows,
	)
	return layout("巡检", "patrols", body)
}

func replayBadge(replayed bool) string {
	if replayed {
		return `<span class="badge warn">重放</span>`
	}
	return `<span class="badge">原始</span>`
}
