package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"orglang/go-engine/internal/lib/diagnostic"

	"github.com/ogen-go/ogen/ogenerrors"

	"orglang/go-engine/internal/adt/descroot"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
)

func ogenErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	r = r.WithContext(ctx)
	diagnostic.RecordError(ctx, err)
	if errors.Is(err, descroot.ErrConcurrentModification) ||
		errors.Is(err, pooldescterm.ErrAlreadyExists) ||
		errors.Is(err, pooldesctype.ErrAlreadyExists) ||
		errors.Is(err, procdescterm.ErrAlreadyExists) ||
		errors.Is(err, procdesctype.ErrAlreadyExists) {
		diagnostic.WriteProblem(w, r, http.StatusConflict, http.StatusText(http.StatusConflict))
		return
	}

	// Keep ogen's status mapping while writing the error directly as RFC 9457.
	diagnostic.WriteProblem(w, r, ogenerrors.ErrorCode(err), err.Error())
}
