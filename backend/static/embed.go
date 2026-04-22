package staticassets

import "embed"

// Files contains the production fallback frontend bundled into the backend binary.
//
//go:embed index.html assets/*
var Files embed.FS
