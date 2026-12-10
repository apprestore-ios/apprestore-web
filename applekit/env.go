package applekit

import "github.com/apprestore-ios/apprestore-web/applekit/internal/env"

// RunningInIsh reports the cached result of iSH host detection.
func RunningInIsh() bool { return env.IsIsh() }
