package transcript

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewAskRecordRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		c := ui.Current()
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Padding(12, 14),
				style.Gap(10),
				style.Radius(10),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					title, tint := locales.BoardAnswered(), style.Palette.Accent
					if row.AskDeclined {
						title, tint = locales.BoardDeclined(), style.Palette.TextMuted
					}
					theme.StaticIcon("message-circle-question", 16, tint)
					ui.Text(title).Style(style.FontSize(13), style.FontWeight(600))
				})
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					for idx, line := range row.AskLines {
						viewAskRecordLine(st, hub, fmt.Sprintf("ask:%s:%d", slot.ID, idx), line, idx > 0)
					}
				})
				if len(row.AskFiles) > 0 {
					ui.Row().Style(style.Gap(6), style.Wrap(true), style.MaxWidth(style.Fill)).Children(func() {
						for idx, f := range row.AskFiles {
							viewUserInlineChip(c, ts, fmt.Sprintf("%s:file:%d", slot.ID, idx), "paperclip", f.Name, f.Path, style.Palette.Text, nil)
						}
					})
				}
				if len(row.Images) > 0 {
					viewImageThumbnails(st, row.ID+":img", row.Images, locales.ImageLabel(), 120, 90, ui.Cover, false)
				}
			})
		})
	})
}

func viewAskRecordLine(st *State, hub *session.Hub, key string, line session.AskRecordLine, divided bool) {
	chosen, chosenColor := line.Chosen, style.Palette.Text
	if chosen == "" {
		chosen, chosenColor = locales.BoardSkip(), style.Palette.TextMuted
	}
	body := func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(line.Question).Style(style.FontSize(13), style.FontWeight(500))
			ui.Text(chosen).Style(style.FontSize(12.5), style.TextColor(chosenColor))
		})
	}
	rowStyle := style.Of(style.Width(style.Fill), style.Gap(8), style.Align(style.Center), style.Padding(8, 0))
	if divided {
		rowStyle = style.Of(rowStyle, style.BorderWidth(1, 0, 0, 0), style.BorderColor(theme.BorderSubtle))
	}
	if len(line.Others) == 0 {
		ui.Row().Style(rowStyle).Children(body)
		return
	}
	open := ui.NewSignal(isExpanded(hub, key))
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key(key).
		Label(strings.TrimSpace(line.Question+" "+chosen)).
		Style(rowStyle, style.Cursor(style.CursorPointer)).
		OnChange(func() {
			st.HoldPlace()
			setExpanded(hub, key, open.Peek())
		})
	tr.Children(func() {
		body()
		viewDisclosureChevron(tr, open, 14)
	})
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(0, 0, 8, 0), collapsePanelMotion())
		ui.Text(locales.BoardOtherOptions(strings.Join(line.Others, " · "))).Style(
			style.FontSize(12),
			style.TextColor(style.Palette.TextMuted),
		)
	})
}
