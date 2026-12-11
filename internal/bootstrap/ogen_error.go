package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/lib/diagnostic"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	poolexeceval "orglang/go-engine/internal/pool/execeval/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

func ogenErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	r = r.WithContext(ctx)
	diagnostic.RecordError(ctx, err)

	status := ogenerrors.ErrorCode(err)
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification),
		errors.Is(err, pooldescterm.ErrAlreadyExists),
		errors.Is(err, pooldesctype.ErrAlreadyExists),
		errors.Is(err, procdescterm.ErrAlreadyExists),
		errors.Is(err, procdesctype.ErrAlreadyExists),
		errors.Is(err, poolexeceval.ErrConcurrentModification),
		errors.Is(err, procexeceval.ErrConcurrentModification):
		status = http.StatusConflict
	case errors.Is(err, descroot.ErrDoesNotExist),
		errors.Is(err, pooldescterm.ErrTermMissing),
		errors.Is(err, pooldescterm.ErrDefMissing),
		errors.Is(err, pooldescterm.ErrDecMissing),
		errors.Is(err, pooldesctype.ErrTypeMissing),
		errors.Is(err, pooldesctype.ErrDefMissing),
		errors.Is(err, pooldesctype.ErrDecMissing),
		errors.Is(err, procdescterm.ErrTermMissing),
		errors.Is(err, procdescterm.ErrDefMissing),
		errors.Is(err, procdescterm.ErrDecMissing),
		errors.Is(err, procdesctype.ErrTypeMissing),
		errors.Is(err, procdesctype.ErrDefMissing),
		errors.Is(err, procdesctype.ErrDecMissing),
		errors.Is(err, poolexeceval.ErrExecutionMissing),
		errors.Is(err, procexeceval.ErrExecutionMissing):
		status = http.StatusNotFound
	case errors.Is(err, descimp.ErrDoesNotExist),
		errors.Is(err, descimp.ErrSelfReference),
		errors.Is(err, descimp.ErrImporteeNamespaceMismatch):
		status = http.StatusBadRequest
	default:
		// Keep Ogen's default status mapping.
	}

	diagnostic.WriteProblem(w, r, status, err.Error())
}
