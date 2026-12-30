//go:build !windows && !linux && !android && !ios

package core

import wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

func (a *App) pushToast(title, body string, data map[string]any, silent bool) error {
	if a.ctx == nil {
		return nil
	}
	return wruntime.SendNotification(a.ctx, wruntime.NotificationOptions{ID: newID(), Title: title, Body: body, Data: data})
}
