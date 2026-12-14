package settings

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	expandPanelTx   = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}
	expandChevronTx = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}
)

func expandPanelMotion() s.Attr {
	return s.Of(
		ui.Animate(expandPanelTx),
		s.Enter(s.Collapse(true), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.Opacity(0)),
	)
}

func expandChevron(trigger ui.Element, open func() bool, size float32) ui.Element {
	return theme.StaticIconFor(trigger, "chevron-right", size, s.Palette.TextMuted, s.Palette.Text).Style(
		ui.Animate(expandChevronTx),
		s.Dynamic(func() s.Attr {
			if open() {
				return s.Rotate(90)
			}
			return s.Rotate(0)
		}),
	)
}
