package board

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestBannerOrdersWidgetsThenStatus(t *testing.T) {
	items := BannerItems([]gateway.ExtensionUIWidget{
		{Key: "below", Lines: []string{"b"}, Placement: "belowEditor"},
		{Key: "above", Lines: []string{"a"}, Placement: "aboveEditor"},
	}, map[string]string{"z": "zz", "y": "yy"})
	var got []string
	for _, it := range items {
		got = append(got, it.Key)
	}
	want := []string{"w:above", "w:below", "s:y", "s:z"}
	if len(got) != len(want) {
		t.Fatalf("items = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("items = %v, want %v", got, want)
		}
	}
}

func TestDismissedBannerReturnsWhenContentChanges(t *testing.T) {
	st := NewState()
	st.syncBanner("s1", BannerItems(nil, map[string]string{"git": "main"}))
	st.DismissBanner()
	if !st.Banner.Peek().Dismissed {
		t.Fatal("banner not dismissed")
	}

	st.syncBanner("s1", BannerItems(nil, map[string]string{"git": "main"}))
	if !st.Banner.Peek().Dismissed {
		t.Fatal("unchanged content reopened the banner")
	}

	st.syncBanner("s1", BannerItems(nil, map[string]string{"git": "dev"}))
	if st.Banner.Peek().Dismissed {
		t.Fatal("changed content stayed hidden")
	}

	st.DismissBanner()
	st.RestoreBanner()
	if st.Banner.Peek().Dismissed {
		t.Fatal("restore did not show the banner")
	}
}
