package composer

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewContextRing(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.Show(func() bool {
		u := st.ContextUsageSig.Get()
		return st.HasModelPicker.Get() && u != nil && u.Window > 0
	}, func() {
		usage := func() *gateway.ContextUsageEstimate { return st.ContextUsageSig.Get() }
		btn := ui.ButtonBase().Key("context-ring").
			Label(func() string {
				u := usage()
				if u == nil {
					return ""
				}
				return locales.ContextUsageLabel(formatShare(u.Used, u.Window))
			}).
			Tooltip(func() string {
				u := usage()
				if u == nil {
					return ""
				}
				return fmt.Sprintf("%s · %s / %s", formatShare(u.Used, u.Window), formatTokens(u.Used), formatTokens(u.Window))
			}).
			Style(
				s.Width(30),
				s.Height(30),
				s.Radius(8),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if st.ContextOpen.Get() {
						return s.Palette.SurfaceHover
					}
					return s.Transparent
				}),
			)
		btn.Children(func() {
			ring := ui.Box().Style(s.Width(17), s.Height(17))
			ring.Draw(func(p *ui.Painter, r ui.Rect) { drawContextRing(p, r, st.ContextUsageSig.Peek()) })
			ui.Watch(st.ContextUsageSig.Get, func(_, _ *gateway.ContextUsageEstimate) { ring.Repaint() })
		})
		btn.OnClick(func() { st.ContextOpen.Set(!st.ContextOpen.Peek()) })
		ui.Watch(st.ContextOpen.Get, func(open, _ bool) {
			if open {
				hub.RefreshContextUsage(hub.ActiveSessionID)
				return
			}
			st.ContextFocus.Set("")
		})
		ui.PopoverBase(btn, st.ContextOpen, func(panel ui.Element) {
			panel.Style(
				s.Width(668),
				s.Radius(12),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(s.BoxShadow{X: 0, Y: 14, Blur: 36, Spread: 0, Color: s.RGBA(0, 0, 0, 0.34)}),
				s.Overflow(s.Clip),
			).Label(locales.ContextWindowTitle())
			viewContextPanel(ts, st, hub)
		}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8})
	})
}

func viewContextPanel(ts *theme.ThemeState, st *State, hub *session.Hub) {
	usage := func() *gateway.ContextUsageEstimate {
		if u := st.ContextUsageSig.Get(); u != nil {
			return u
		}
		return &gateway.ContextUsageEstimate{}
	}
	muted := func(size float32) []s.Attr {
		return []s.Attr{s.FontSize(func() float32 { return ts.FontPx(size) }), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)}
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(18, 20, 14, 20), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.End)).Children(func() {
					ui.Text(func() string { return formatTokens(usage().Used) }).
						Style(s.FontSize(func() float32 { return ts.FontPx(22) }), s.FontWeight(600)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					ui.Text(func() string { return locales.ContextOfTokens(formatTokens(usage().Window)) }).Style(muted(13)...)
				})
				ui.Text(func() string {
					u := usage()
					return locales.ContextUsedFree(formatShare(u.Used, u.Window), formatTokens(contextFree(u)))
				}).Style(muted(12.5)...)
			})
			ui.Row().Style(
				s.Gap(6),
				s.Align(s.Center),
				s.Padding(4, 12),
				s.Radius(999),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.NoShrink(true),
			).Children(func() {
				ui.Text(func() string {
					st.ModelRev.Get()
					title, _ := modelTriggerTitle(hub, st.CurrentModelSig.Get())
					return title
				}).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.FontWeight(500), s.MaxLines(1))
				ui.Text(func() string { return formatTokens(usage().Window) }).Style(muted(12.5)...)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(24), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Gap(8), s.NoShrink(true)).Children(func() {
				viewContextGrid(st)
				ui.Row().Style(s.Width(ctxGridW), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return locales.ContextCellSize(formatTokens(usage().Window / ctxCells)) }).Style(muted(12)...)
					ui.Spacer()
					ui.Text(func() string {
						u := usage()
						if !u.AutoCompact {
							return locales.ContextAutoCompactOff()
						}
						return "- - -  " + locales.ContextCompactsAt(formatTokens(contextLine(u)))
					}).Style(muted(12)...)
				})
			})
			viewContextLegend(ts, st, usage)
		})

		ui.Divider()
		viewContextFooter(ts, st, hub, usage)
	})
}

func viewContextGrid(st *State) {
	grid := ui.Box().Key("context-grid").
		Label(func() string {
			u := st.ContextUsageSig.Get()
			if u == nil {
				return ""
			}
			return locales.ContextUsageLabel(formatShare(u.Used, u.Window))
		}).
		Style(s.Width(ctxGridW), s.Height(ctxGridH), s.NoShrink(true), s.Cursor(func() s.CursorShape {
			if st.ContextFocus.Get() != "" {
				return s.CursorPointer
			}
			return s.CursorDefault
		}))
	grid.Draw(func(p *ui.Painter, r ui.Rect) {
		drawContextGrid(p, r, st.ContextUsageSig.Peek(), st.ContextFocus.Peek())
	})
	grid.OnPointerMove(func(x, y float32) {
		if key := contextCellKey(st.ContextUsageSig.Peek(), x, y); key != st.ContextFocus.Peek() {
			st.ContextFocus.Set(key)
		}
	})
	grid.OnHover(func(in bool) {
		if !in {
			st.ContextFocus.Set("")
		}
	})
	grid.OnClick(func() {
		if key := st.ContextFocus.Peek(); key != "" {
			st.ContextPreview.Set(key)
		}
	})
	ui.Watch(st.ContextFocus.Get, func(_, _ string) { grid.Repaint() })
	ui.Watch(st.ContextUsageSig.Get, func(_, _ *gateway.ContextUsageEstimate) { grid.Repaint() })
}

func viewContextLegend(ts *theme.ThemeState, st *State, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(13) }
	numbers := func(tokens, share func() string, dim func() bool) {
		ui.Text(tokens).Style(s.FontSize(size), s.MaxLines(1), s.TextColor(func() s.Color {
			if dim() {
				return s.Palette.TextMuted
			}
			return s.Palette.Text
		})).ContentTransition(ui.ContentTransition{Numeric: true})
		ui.Text(share).Style(s.Width(48), s.TextAlign(s.End), s.FontSize(size), s.TextColor(s.Palette.TextMuted), s.MaxLines(1)).
			ContentTransition(ui.ContentTransition{Numeric: true})
	}
	swatch := func(attrs ...s.Attr) {
		ui.Box().Style(append([]s.Attr{s.Width(10), s.Height(10), s.Radius(3), s.NoShrink(true)}, attrs...)...)
	}
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		for i, seg := range contextSegments(nil) {
			idx := i
			key := seg.key
			tokens := func() int { return contextSegments(usage())[idx].tokens }
			row := ui.ButtonBase().Key("context-seg-"+key).
				Label(func() string { return contextSegments(usage())[idx].label + " " + formatTokens(tokens()) }).
				Style(
					s.Width(s.Fill),
					s.Padding(6, 8),
					s.Gap(10),
					s.Radius(8),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(theme.HoverBg)),
					s.Opacity(func() float32 {
						if f := st.ContextFocus.Get(); f != "" && f != key {
							return 0.45
						}
						return 1
					}),
				).
				OnHover(func(in bool) {
					if in {
						st.ContextFocus.Set(key)
					} else if st.ContextFocus.Peek() == key {
						st.ContextFocus.Set("")
					}
				}).
				OnClick(func() { st.ContextPreview.Set(key) })
			row.Children(func() {
				swatch(s.Background(seg.color))
				ui.Text(seg.label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.MaxLines(1), s.TextColor(func() s.Color {
					if tokens() == 0 {
						return s.Palette.TextMuted
					}
					return s.Palette.Text
				}))
				numbers(
					func() string { return formatTokens(tokens()) },
					func() string { return formatShare(tokens(), usage().Window) },
					func() bool { return tokens() == 0 },
				)
			})
		}
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(4, 8), s.Background(theme.BorderSubtle))
		static := func(label string, tokens func() int, swatchAttrs ...s.Attr) {
			ui.Row().Style(s.Width(s.Fill), s.Padding(6, 8), s.Gap(10), s.Align(s.Center)).Children(func() {
				swatch(swatchAttrs...)
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.FontSize(size), s.MaxLines(1))
				numbers(
					func() string { return formatTokens(tokens()) },
					func() string { return formatShare(tokens(), usage().Window) },
					func() bool { return false },
				)
			})
		}
		static(locales.ContextSegFree(), func() int { return contextFree(usage()) }, s.Background(theme.ContextFreeCell))
		static(locales.ContextSegReserved(), func() int { return usage().ReserveTokens }, s.BorderWidth(1), s.BorderColor(theme.ContextReserveCell))
	})
}

func viewContextFooter(ts *theme.ThemeState, st *State, hub *session.Hub, usage func() *gateway.ContextUsageEstimate) {
	size := func() float32 { return ts.FontPx(12.5) }
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() string {
					u := usage()
					switch {
					case st.CompactingSig.Get():
						return "busy"
					case u.LastCompaction == nil || !u.AutoCompact:
						return ""
					case u.Used > contextLine(u):
						return "over"
					}
					return "done"
				}, func(state string) {
					switch state {
					case "busy":
						ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Cyan))
						ui.Text(locales.ActivityCompacting()).Style(s.FontSize(size), s.TextColor(theme.Cyan), s.MaxLines(1))
					case "over":
						theme.StaticIcon("triangle-alert", 15, theme.WarningSolid)
						ui.Text(func() string {
							u := usage()
							big := contextSeg{}
							for _, sg := range contextSegments(u) {
								if sg.fixed && sg.tokens > big.tokens {
									big = sg
								}
							}
							return locales.ContextStillOver(big.label, formatTokens(big.tokens))
						}).Style(s.FontSize(size), s.TextColor(theme.WarningSolid), s.MaxLines(1))
					case "done":
						theme.StaticIcon("circle-check", 15, s.Palette.Success)
						ui.Text(func() string {
							c := usage().LastCompaction
							if c == nil {
								return ""
							}
							return locales.ContextCompacted(
								formatTokens(c.TokensBefore),
								formatTokens(c.SummaryTokens),
								session.FormatRelativeTime(c.At, time.Now()),
							)
						}).Style(s.FontSize(size), s.MaxLines(1))
					}
				})
			})
			theme.SecondaryButton(locales.ContextCompactNow()).Key("context-compact").
				Disabled(func() bool { return st.StreamingSig.Get() || st.CompactingSig.Get() || usage().Used == 0 }).
				OnClick(func() { hub.RunCompact("") })
		})
		ui.Show(func() bool { return usage().Tokens != nil }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Wrap(true), s.Align(s.Center)).Children(func() {
				ui.Text(locales.ContextSessionTotal()).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
				pair := func(label string, value func(t gateway.ContextUsageTokens) string) {
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Text(label).Style(s.FontSize(size), s.TextColor(s.Palette.TextMuted))
						ui.Text(func() string {
							if t := usage().Tokens; t != nil {
								return value(*t)
							}
							return ""
						}).Style(s.FontSize(size), s.FontWeight(500)).ContentTransition(ui.ContentTransition{Numeric: true})
					})
				}
				pair(locales.ContextInput(), func(t gateway.ContextUsageTokens) string { return formatTokens(t.Input) })
				pair(locales.ContextOutput(), func(t gateway.ContextUsageTokens) string { return formatTokens(t.Output) })
				pair(locales.ContextCacheRead(), func(t gateway.ContextUsageTokens) string { return formatTokens(t.CacheRead) })
				pair(locales.ContextCacheWrite(), func(t gateway.ContextUsageTokens) string { return formatTokens(t.CacheWrite) })
				pair(locales.ContextCost(), func(t gateway.ContextUsageTokens) string { return fmt.Sprintf("$%.2f", t.Cost) })
			})
		})
	})
}

func viewContextPreview(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.DialogFor(st.ContextPreview, func(key string, panel ui.Element) {
		var seg contextSeg
		for _, sg := range contextSegments(st.ContextUsageSig.Peek()) {
			if sg.key == key {
				seg = sg
			}
		}
		content := ui.NewSignal(locales.ContextPreviewLoading())
		hub.LoadContextPreview(key, func(p *gateway.ContextUsagePreview, err error) {
			switch {
			case err != nil:
				content.Set(locales.ContextPreviewFailed(err.Error()))
			case p != nil:
				content.Set(p.Content)
			}
		})
		panel.Style(
			s.Width(760),
			s.MaxWidth(s.Percent(94)),
			s.MaxHeight(s.Percent(80)),
			s.Radius(12),
			s.Background(theme.SidebarBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.32)}),
			s.Overflow(s.Clip),
		).Label(seg.label)
		ui.Column().Style(s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 12, 12, 18), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(10), s.Height(10), s.Radius(3), s.Background(seg.color))
				ui.Text(seg.label).Style(s.FontSize(func() float32 { return ts.FontPx(14) }), s.FontWeight(600))
				ui.Spacer()
				ui.Text(func() string {
					u := st.ContextUsageSig.Get()
					if u == nil {
						return ""
					}
					for _, sg := range contextSegments(u) {
						if sg.key == key {
							return formatTokens(sg.tokens) + " · " + formatShare(sg.tokens, u.Window)
						}
					}
					return ""
				}).Style(s.FontSize(func() float32 { return ts.FontPx(12.5) }), s.TextColor(s.Palette.TextMuted))
				theme.CloseIconButton(locales.CommonClose()).Key("context-preview-close").OnClick(func() {
					st.ContextPreview.Set("")
				})
			})
			ui.Divider()
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(14, 20)).Children(func() {
					markdown.View(content.Get, &markdown.Options{})
				})
			})
		})
	})
}
