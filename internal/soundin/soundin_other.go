//go:build !linux && !darwin

package soundin

import "context"

func Available() map[string]bool { return map[string]bool{} }

func open(context.Context, string, *sink, func()) error { return ErrNone }
