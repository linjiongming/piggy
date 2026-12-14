package board

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewRadioIndicator(picked func() bool) {
	ui.Row().Style(
		s.Width(16),
		s.Height(16),
		s.Radius(8),
		s.NoShrink(true),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.BorderWidth(1.5),
		s.BorderColor(func() s.Color {
			if picked() {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted.Alpha(0.6)
		}),
		s.Background(func() s.Color {
			if picked() {
				return s.Palette.Accent
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Show(picked, func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.AccentText))
		})
	})
}

func viewCheckIndicator(picked func() bool) {
	ui.Row().Style(
		s.Width(16),
		s.Height(16),
		s.Radius(4),
		s.NoShrink(true),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.BorderWidth(1.5),
		s.BorderColor(func() s.Color {
			if picked() {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted.Alpha(0.6)
		}),
		s.Background(func() s.Color {
			if picked() {
				return s.Palette.Accent
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Show(picked, func() {
			theme.StaticIcon("check", 11, s.Palette.AccentText)
		})
	})
}

func viewQuestionTitle(question string) {
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Start), s.Padding(3, 0, 0, 0)).Children(func() {
		theme.StaticIcon("message-circle-question", 16, s.Palette.Accent).Style(s.Margin(3, 0, 0, 0))
		ui.Text(question).Style(s.FontWeight(600), s.FontSize(14.5), s.Grow(1), s.MinWidth(0))
	})
}

func viewSelect(st *State, b *session.Board, q session.BoardQuestion, submit, cancel func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
		viewQuestionTitle(q.Question)
		theme.IconButton("x", locales.CommonCancel()).Key("board-cancel").OnClick(cancel)
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		for idx, opt := range q.Options {
			picked := func() bool { return st.FocusIdx.Get() == idx }
			row := ui.Row().Key(fmt.Sprintf("radio:%s:%d", b.ID, idx)).Label(opt.Label).Style(
				s.Width(s.Fill),
				s.Padding(8, 11),
				s.Gap(10),
				s.Radius(9),
				s.Align(s.Center),
				s.BorderWidth(1),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if picked() {
						return theme.SelectedBg
					}
					return s.Palette.Background.Alpha(0.55)
				}),
				s.BorderColor(func() s.Color {
					if picked() {
						return s.Palette.Accent
					}
					return s.Palette.Border
				}),
			)
			row.Children(func() {
				viewRadioIndicator(picked)
				ui.Text(opt.Label).Style(
					s.FontSize(13.5),
					s.FontWeight(func() s.Weight {
						if picked() {
							return 500
						}
						return 400
					}),
					s.Grow(1),
					s.MinWidth(0),
				)
				if idx < 9 {
					ui.Text(strconv.Itoa(idx+1)).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				}
			})
			row.OnClick(func() { st.FocusIdx.Set(idx) })
			row.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
					st.FocusIdx.Set(idx)
					submit()
				}
			})
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		if n := min(len(q.Options), 9); n > 0 {
			ui.Text(locales.BoardSelectHint(n)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
		} else {
			ui.Spacer()
		}
		theme.SecondaryButton(locales.CommonCancel()).Key("board-select-cancel").OnClick(cancel)
		theme.PrimaryButton(locales.BoardConfirm()).Key("board-select-confirm").OnClick(submit)
	})
}
