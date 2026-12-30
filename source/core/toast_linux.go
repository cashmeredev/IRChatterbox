//go:build linux && !android

package core

import (
	"sync"

	"github.com/godbus/dbus/v5"
)

const (
	notifyIface = "org.freedesktop.Notifications"
	notifyPath  = "/org/freedesktop/Notifications"
)

var theToasts struct {
	mu   sync.Mutex
	conn *dbus.Conn
	data map[uint32]map[string]any
}

func (a *App) pushToast(title, body string, data map[string]any, silent bool) error {
	if a.ctx == nil {
		return nil
	}
	t := &theToasts
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.conn == nil || !t.conn.Connected() {
		conn, err := dbus.ConnectSessionBus()
		if err != nil {
			return err
		}
		if err := conn.AddMatchSignal(dbus.WithMatchInterface(notifyIface), dbus.WithMatchObjectPath(notifyPath)); err != nil {
			conn.Close()
			return err
		}
		signals := make(chan *dbus.Signal, 16)
		conn.Signal(signals)
		t.conn = conn
		t.data = map[uint32]map[string]any{}
		go a.watchToasts(signals)
	}
	var id uint32
	err := t.conn.Object(notifyIface, notifyPath).Call(notifyIface+".Notify", 0,
		"IRChatterbox", uint32(0), "", title, body, []string{"default", "Open"}, map[string]dbus.Variant{}, int32(-1)).Store(&id)
	if err != nil {
		return err
	}
	t.data[id] = data
	return nil
}

func (a *App) watchToasts(signals <-chan *dbus.Signal) {
	tokens := map[uint32]string{}
	for sig := range signals {
		if len(sig.Body) < 2 {
			continue
		}
		id, _ := sig.Body[0].(uint32)
		theToasts.mu.Lock()
		data, ours := theToasts.data[id]
		if sig.Name == notifyIface+".NotificationClosed" {
			delete(theToasts.data, id)
		}
		theToasts.mu.Unlock()
		if !ours {
			continue
		}
		switch sig.Name {
		case notifyIface + ".ActivationToken":
			tokens[id], _ = sig.Body[1].(string)
		case notifyIface + ".ActionInvoked":
			setActivationToken(tokens[id])
			delete(tokens, id)
			a.openFromToast(data)
		case notifyIface + ".NotificationClosed":
			delete(tokens, id)
		}
	}
}
