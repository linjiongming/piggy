package composer

import (
	"fmt"
	"math"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ctxCols     = 20
	ctxRows     = 10
	ctxCells    = ctxCols * ctxRows
	ctxCellSize = float32(16)
	ctxCellGap  = float32(3)
	ctxGridW    = ctxCols*ctxCellSize + (ctxCols-1)*ctxCellGap
	ctxGridH    = ctxRows*ctxCellSize + (ctxRows-1)*ctxCellGap
	ctxWarnAt   = 0.85
)

type contextSeg struct {
	key    string
	label  string
	color  s.Color
	tokens int
	fixed  bool
}

func contextSegments(u *gateway.ContextUsageEstimate) []contextSeg {
	g := gateway.ContextUsageSegments{}
	if u != nil && u.Segments != nil {
		g = *u.Segments
	}
	return []contextSeg{
		{"systemPrompt", locales.ContextSegSystemPrompt(), theme.ContextSystemPrompt, g.SystemPrompt, true},
		{"memory", locales.ContextSegMemory(), theme.ContextMemory, g.Memory, true},
		{"skills", locales.ContextSegSkills(), theme.ContextSkills, g.Skills, true},
		{"tools", locales.ContextSegTools(), theme.ContextTools, g.Tools, true},
		{"mcpTools", locales.ContextSegMcpTools(), theme.ContextMcpTools, g.McpTools, true},
		{"toolResults", locales.ContextSegToolResults(), theme.ContextToolResults, g.ToolResults, false},
		{"summary", locales.ContextSegSummary(), theme.ContextSummary, g.Summary, false},
		{"conversation", locales.ContextSegConversation(), theme.ContextConversation, g.Conversation, false},
	}
}

func contextLine(u *gateway.ContextUsageEstimate) int {
	return max(0, u.Window-u.ReserveTokens)
}

func contextFree(u *gateway.ContextUsageEstimate) int {
	return max(0, u.Window-u.Used-u.ReserveTokens)
}

func contextLevelColor(u *gateway.ContextUsageEstimate) s.Color {
	line := float64(contextLine(u))
	used := float64(u.Used)
	switch {
	case u.AutoCompact && used > line:
		return theme.DangerSolid
	case u.AutoCompact && used >= line*ctxWarnAt, !u.AutoCompact && used >= float64(u.Window)*0.9:
		return theme.WarningSolid
	}
	return s.Palette.TextMuted
}

func formatTokens(n int) string {
	trim := func(v string) string { return strings.TrimSuffix(v, ".0") }
	switch {
	case n < 1000:
		return fmt.Sprint(max(0, n))
	case n < 10_000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1000)) + "K"
	case n < 1_000_000:
		return fmt.Sprintf("%dK", int(math.Round(float64(n)/1000)))
	}
	return trim(fmt.Sprintf("%.1f", float64(n)/1_000_000)) + "M"
}

func formatShare(n, total int) string {
	if total <= 0 || n <= 0 {
		return "0%"
	}
	p := float64(n) / float64(total) * 100
	if p < 10 {
		return strings.TrimSuffix(fmt.Sprintf("%.1f", p), ".0") + "%"
	}
	return fmt.Sprintf("%d%%", int(math.Round(p)))
}

func contextCells(u *gateway.ContextUsageEstimate, segs []contextSeg) []int {
	cells := make([]int, ctxCells)
	for i := range cells {
		cells[i] = -1
	}
	if u == nil || u.Window <= 0 {
		return cells
	}
	cell := float64(u.Window) / ctxCells
	target := min(ctxCells, int(math.Round(float64(u.Used)/cell)))
	counts := make([]int, len(segs))
	exact := make([]float64, len(segs))
	total := 0
	for i, sg := range segs {
		if sg.tokens <= 0 {
			continue
		}
		exact[i] = float64(sg.tokens) / cell
		counts[i] = max(1, int(exact[i]))
		total += counts[i]
	}
	order := make([]int, len(segs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		fa, fb := exact[order[a]]-math.Floor(exact[order[a]]), exact[order[b]]-math.Floor(exact[order[b]])
		return fa > fb
	})
	for round := 0; total < target && round < len(segs)*ctxCells; round++ {
		if i := order[round%len(order)]; exact[i] > 0 {
			counts[i]++
			total++
		}
	}
	for total > target {
		big := 0
		for i := range counts {
			if counts[i] > counts[big] {
				big = i
			}
		}
		if counts[big] <= 1 {
			break
		}
		counts[big]--
		total--
	}
	at := 0
	for i, n := range counts {
		for j := 0; j < n && at < ctxCells; j++ {
			cells[at] = i
			at++
		}
	}
	return cells
}

func contextLineIndex(u *gateway.ContextUsageEstimate) int {
	if u == nil || u.Window <= 0 {
		return ctxCells
	}
	idx := int(math.Round(float64(contextLine(u)) / (float64(u.Window) / ctxCells)))
	return max(0, min(ctxCells, idx))
}

func ringPath(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return &p
}

func drawContextRing(p *ui.Painter, r ui.Rect, u *gateway.ContextUsageEstimate) {
	if u == nil || u.Window <= 0 {
		return
	}
	const width = float32(2.2)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := min(r.W, r.H)/2 - width/2
	p.StrokePath(ringPath(cx, cy, rad), width, s.Palette.Border)
	if frac := min(float32(1), float32(u.Used)/float32(u.Window)); frac > 0 {
		p.StrokePath(ringPath(cx, cy, rad).Trim(0, frac), width, contextLevelColor(u))
	}
}

func drawContextGrid(p *ui.Painter, r ui.Rect, u *gateway.ContextUsageEstimate, focus string) {
	segs := contextSegments(u)
	cells := contextCells(u, segs)
	line := contextLineIndex(u)
	step := ctxCellSize + ctxCellGap
	for i, seg := range cells {
		box := ui.Rect{X: r.X + float32(i%ctxCols)*step, Y: r.Y + float32(i/ctxCols)*step, W: ctxCellSize, H: ctxCellSize}
		switch {
		case seg >= 0:
			col := segs[seg].color
			if focus != "" && focus != segs[seg].key {
				col = col.Alpha(0.22)
			}
			p.Fill(box, col, 4)
		case i >= line:
			p.Border(box, theme.ContextReserveCell, 1, 4)
		default:
			p.Fill(box, theme.ContextFreeCell, 4)
		}
	}
	if u == nil || !u.AutoCompact || line <= 0 || line >= ctxCells {
		return
	}
	row, col := line/ctxCols, line%ctxCols
	top := func(y int) float32 { return r.Y + float32(y)*step - ctxCellGap/2 }
	x := r.X + float32(col)*step - ctxCellGap/2
	var path ui.Path
	path.Cap(ui.ButtCap).Dash(0, 4, 3)
	switch {
	case col == 0:
		path.MoveTo(r.X-4, top(row))
		path.LineTo(r.X+ctxGridW+4, top(row))
	case row == ctxRows-1:
		path.MoveTo(x, top(row+1))
		path.LineTo(x, top(row))
		path.LineTo(r.X+ctxGridW+4, top(row))
	default:
		path.MoveTo(r.X-4, top(row+1))
		path.LineTo(x, top(row+1))
		path.LineTo(x, top(row))
		path.LineTo(r.X+ctxGridW+4, top(row))
	}
	p.StrokePath(&path, 1.2, s.Palette.TextMuted)
}

func contextCellKey(u *gateway.ContextUsageEstimate, x, y float32) string {
	step := ctxCellSize + ctxCellGap
	if x < 0 || y < 0 || x >= ctxGridW || y >= ctxGridH {
		return ""
	}
	i := int(y/step)*ctxCols + int(x/step)
	segs := contextSegments(u)
	cells := contextCells(u, segs)
	if i < 0 || i >= len(cells) || cells[i] < 0 {
		return ""
	}
	return segs[cells[i]].key
}
