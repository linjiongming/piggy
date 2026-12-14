package transcript

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestStreamingThinkingWithoutTurnPhaseKeepsClockRunning(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s1"
	nowMs := time.Now().UnixMilli()

	hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1",
		Transcript: []gateway.TranscriptItem{
			{
				ID:        "u1",
				Role:      "user",
				Timestamp: nowMs - 4000,
				Content:   []gateway.ContentPart{{Type: "text", Text: "你好"}},
			},
			{
				ID:        "a1",
				Role:      "assistant",
				Status:    "streaming",
				Timestamp: nowMs - 3000,
				Content:   []gateway.ContentPart{{Type: "thinking", Thinking: "让我想想"}},
			},
		},
	})
	st.SyncRows(hub)

	if hub.CurrentPhase() == "turn" {
		t.Fatalf("expected an idle phase so the elapsed clock must follow the live row")
	}
	if !st.ClockRunning.Peek() {
		t.Fatalf("expected the clock to run for a live thinking row after the turn phase is gone")
	}

	tt := ui.NewTester(func() {
		View(ts, st, hub, func() float32 { return 0 })
	}, 900, 700)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("正在思考…") {
		t.Fatalf("expected the thinking row to render live, got %q", tt.Texts())
	}

	st.ClockSig.Set(nowMs + 9000)
	tt.Frame()
	if !tt.HasText("12s") {
		t.Fatalf("expected the live elapsed to follow the clock, got %q", tt.Texts())
	}
}
