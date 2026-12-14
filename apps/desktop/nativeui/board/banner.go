package board

import (
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type BannerItem struct {
	Key   string
	Lines []string
}

type Banner struct {
	SessionID string
	Items     []BannerItem
	Sig       string
	Dismissed bool
}

type Outdated struct {
	Show bool
	Busy bool
}

func sameBanner(a, b Banner) bool {
	return a.SessionID == b.SessionID && a.Sig == b.Sig && a.Dismissed == b.Dismissed
}

func BannerItems(widgets []gateway.ExtensionUIWidget, status map[string]string) []BannerItem {
	items := make([]BannerItem, 0, len(widgets)+len(status))
	for _, below := range []bool{false, true} {
		for _, w := range widgets {
			if (w.Placement == "belowEditor") != below || len(w.Lines) == 0 {
				continue
			}
			items = append(items, BannerItem{Key: "w:" + w.Key, Lines: w.Lines})
		}
	}
	keys := make([]string, 0, len(status))
	for k, v := range status {
		if strings.TrimSpace(v) != "" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		items = append(items, BannerItem{Key: "s:" + k, Lines: []string{status[k]}})
	}
	return items
}

func bannerSig(items []BannerItem) string {
	var b strings.Builder
	for _, it := range items {
		b.WriteString(it.Key)
		for _, line := range it.Lines {
			b.WriteByte(0x1f)
			b.WriteString(line)
		}
		b.WriteByte(0x1e)
	}
	return b.String()
}

func BannerSummary(items []BannerItem) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		if line := strings.TrimSpace(strings.Join(it.Lines, " ")); line != "" {
			parts = append(parts, line)
		}
	}
	return strings.Join(parts, "  ·  ")
}

func (s *State) syncBanner(sessionID string, items []BannerItem) {
	prev := s.Banner.Peek()
	sig := bannerSig(items)
	if prev.SessionID != sessionID || len(items) <= 1 {
		s.BannerExpanded.Set(false)
	}
	s.Banner.Set(Banner{
		SessionID: sessionID,
		Items:     items,
		Sig:       sig,
		Dismissed: len(items) > 0 && s.dismissed[sessionID] == sig,
	})
}

func (s *State) DismissBanner() {
	cur := s.Banner.Peek()
	if cur.SessionID == "" || len(cur.Items) == 0 {
		return
	}
	s.dismissed[cur.SessionID] = cur.Sig
	s.BannerExpanded.Set(false)
	s.syncBanner(cur.SessionID, cur.Items)
}

func (s *State) RestoreBanner() {
	cur := s.Banner.Peek()
	delete(s.dismissed, cur.SessionID)
	s.syncBanner(cur.SessionID, cur.Items)
}
