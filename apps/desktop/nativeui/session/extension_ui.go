package session

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func extensionShortName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return name
	}
	base := filepath.Base(name)
	if strings.HasPrefix(base, "index.") {
		if dir := filepath.Base(filepath.Dir(name)); dir != "." && dir != string(filepath.Separator) {
			return dir
		}
	}
	return base
}

func (h *Hub) mirrorExtensionUI(b *Bucket) {
	if b == nil {
		h.ExtStatus = make(map[string]string)
		h.ExtWidgets = nil
		h.ExtTitle = ""
		h.ExtWorkingMessage = ""
		h.ExtensionsOutdated = false
		return
	}
	h.ExtStatus = b.ExtStatus
	h.ExtWidgets = b.ExtWidgets
	h.ExtTitle = b.ExtTitle
	h.ExtWorkingMessage = b.ExtWorking
	h.ExtensionsOutdated = b.ExtOutdated
}

func (h *Hub) applyExtensionUI(b *Bucket, snap gateway.SessionSnapshot) bool {
	ext := snap.ExtensionUI
	if ext == nil {
		ext = &gateway.ExtensionUISnapshot{}
	}
	b.ExtOutdated = snap.ExtensionsOutdated
	b.ExtTitle = ext.Title
	b.ExtWorking = ext.WorkingMessage
	b.ExtStatus = maps.Clone(ext.Statuses)
	if b.ExtStatus == nil {
		b.ExtStatus = make(map[string]string)
	}
	b.ExtWidgets = slices.Clone(ext.Widgets)
	if snap.ID == h.ActiveSessionID {
		h.mirrorExtensionUI(b)
	}
	return h.syncExtDialogs(snap.ID, ext.Dialogs)
}

func (h *Hub) syncExtDialogs(sessionID string, dialogs []gateway.ExtensionUIRequest) bool {
	prev := make(map[string]bool)
	kept := make([]PendingExtensionDialog, 0, len(h.ExtDialogs)+len(dialogs))
	for _, d := range h.ExtDialogs {
		if d.SessionID == sessionID {
			prev[d.Request.ID] = true
			continue
		}
		kept = append(kept, d)
	}
	live := make(map[string]bool, len(dialogs))
	changed := false
	for _, req := range dialogs {
		live[req.ID] = true
		if _, answered := h.answeredExt[req.ID]; answered || ExtensionBoard(req) == nil {
			continue
		}
		kept = append(kept, PendingExtensionDialog{SessionID: sessionID, Request: req})
		if !prev[req.ID] {
			changed = true
			h.emitSessionEvent("input", sessionID, h.sessionNotificationTitle(sessionID), dialogBody(req))
		}
		delete(prev, req.ID)
	}
	for id, sid := range h.answeredExt {
		if sid == sessionID && !live[id] {
			delete(h.answeredExt, id)
		}
	}
	h.ExtDialogs = kept
	return changed || len(prev) > 0
}

func dialogBody(req gateway.ExtensionUIRequest) string {
	if body := strings.TrimSpace(req.Title); body != "" {
		return body
	}
	return strings.TrimSpace(req.Message)
}

func (h *Hub) HandleExtensionUIRequest(sessionID string, req gateway.ExtensionUIRequest) {
	switch req.Method {
	case "select", "confirm", "input", "editor":
		if _, answered := h.answeredExt[req.ID]; answered {
			return
		}
		for _, d := range h.ExtDialogs {
			if d.Request.ID == req.ID {
				return
			}
		}
		h.ExtDialogs = append(h.ExtDialogs, PendingExtensionDialog{SessionID: sessionID, Request: req})
		h.emitSessionEvent("input", sessionID, h.sessionNotificationTitle(sessionID), dialogBody(req))
		h.emitStateChanged()
	case "notify":
		h.Notify(req.NotifyType, req.Message)
	case "setStatus":
		b := h.Bucket(sessionID)
		if b == nil {
			return
		}
		status := maps.Clone(b.ExtStatus)
		if status == nil {
			status = make(map[string]string)
		}
		if req.StatusText == nil || *req.StatusText == "" {
			delete(status, req.StatusKey)
		} else {
			status[req.StatusKey] = *req.StatusText
		}
		b.ExtStatus = status
		h.extensionUIChanged(b)
	case "setWidget":
		b := h.Bucket(sessionID)
		if b == nil {
			return
		}
		widgets := slices.DeleteFunc(slices.Clone(b.ExtWidgets), func(w gateway.ExtensionUIWidget) bool {
			return w.Key == req.WidgetKey
		})
		if len(req.WidgetLines) > 0 {
			next := gateway.ExtensionUIWidget{Key: req.WidgetKey, Lines: slices.Clone(req.WidgetLines), Placement: req.WidgetPlacement}
			if idx := slices.IndexFunc(b.ExtWidgets, func(w gateway.ExtensionUIWidget) bool { return w.Key == req.WidgetKey }); idx >= 0 {
				widgets = slices.Insert(widgets, idx, next)
			} else {
				widgets = append(widgets, next)
			}
		}
		b.ExtWidgets = widgets
		h.extensionUIChanged(b)
	case "setTitle":
		if b := h.Bucket(sessionID); b != nil {
			b.ExtTitle = strings.TrimSpace(req.Title)
			h.extensionUIChanged(b)
		}
	case "set_editor_text":
		b := h.Bucket(sessionID)
		if b == nil {
			return
		}
		if sessionID != h.ActiveSessionID {
			b.Draft = editorText(b.Draft, req)
			return
		}
		cur := h.Draft
		if h.Hooks.ReadDraft != nil {
			cur = h.Hooks.ReadDraft()
		}
		h.Draft = editorText(cur, req)
		b.Draft = h.Draft
		h.emitComposerReset()
	}
}

func editorText(cur string, req gateway.ExtensionUIRequest) string {
	if req.Mode == "insert" {
		return cur + req.Text
	}
	return req.Text
}

func (h *Hub) extensionUIChanged(b *Bucket) {
	if b.ID != h.ActiveSessionID {
		return
	}
	h.mirrorExtensionUI(b)
	h.emitStateChanged()
}
