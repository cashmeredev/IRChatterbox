//go:build !android && !ios && !(linux && (dev || production))

package core

func setActivationToken(token string) {}
