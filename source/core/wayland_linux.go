//go:build linux && !android && (dev || production)

package core

/*
#cgo pkg-config: gtk+-3.0 gdk-wayland-3.0

#include <stdlib.h>
#include <gdk/gdk.h>
#include <gdk/gdkwayland.h>

static gboolean set_activation_token(gpointer token)
{
	GdkDisplay *display = gdk_display_get_default();
	if (GDK_IS_WAYLAND_DISPLAY(display))
		gdk_wayland_display_set_startup_notification_id(display, token);
	g_free(token);
	return G_SOURCE_REMOVE;
}

static void queue_activation_token(const char *token)
{
	g_idle_add(set_activation_token, g_strdup(token));
}
*/
import "C"

import "unsafe"

func setActivationToken(token string) {
	if token == "" {
		return
	}
	s := C.CString(token)
	defer C.free(unsafe.Pointer(s))
	C.queue_activation_token(s)
}
