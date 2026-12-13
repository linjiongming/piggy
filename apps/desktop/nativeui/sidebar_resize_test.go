package nativeui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestSidebarResizeDropKeepsMainWidth(t *testing.T) {
	t.Setenv("PIGGY_HOME", t.TempDir())
	wb := NewWorkbench(WorkbenchOptions{})
	tt := ui.NewTester(wb.View, 1100, 720)

	widthBefore := wb.sidebar.Width.Peek()
	handle, ok := tt.Find(locales.SidebarResize())
	if !ok {
		t.Fatal("sidebar resize handle not found")
	}
	start := handle.Center()
	tt.PressButton(start, 0, 1)
	for i := 1; i <= 10; i++ {
		tt.MoveTo(ui.Point{X: start.X + float32(i*8), Y: start.Y})
	}
	end := ui.Point{X: start.X + 80, Y: start.Y}
	tt.ReleaseButton(end, 0)

	if got, want := wb.sidebar.Width.Peek(), widthBefore+80; got != want {
		t.Fatalf("width after drag = %v, want %v", got, want)
	}
	mainAtDrop, ok := tt.Find(locales.NoSessionSelected())
	if !ok {
		t.Fatal("main title not found")
	}
	tt.Advance(600 * time.Millisecond)
	mainAfter, ok := tt.Find(locales.NoSessionSelected())
	if !ok {
		t.Fatal("main title not found after settle")
	}
	if mainAtDrop.X != mainAfter.X || mainAtDrop.W != mainAfter.W {
		t.Fatalf("main moved after drop: at drop x=%v w=%v, after settle x=%v w=%v",
			mainAtDrop.X, mainAtDrop.W, mainAfter.X, mainAfter.W)
	}
}
