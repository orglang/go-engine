package core

import (
	"context"

	"orglang/go-engine/internal/adt/descroot"
)

// API edits a Description aggregate atomically.
type API interface {
	EditDesc(context.Context, descroot.RootRef, DescSpec) (descroot.RootPtr, error)
}
