package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
)

func ogenErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, descroot.ErrConcurrentModification),
		errors.Is(err, pooldescterm.ErrAlreadyExists),
		errors.Is(err, pooldesctype.ErrAlreadyExists),
		errors.Is(err, procdescterm.ErrAlreadyExists),
		errors.Is(err, procdesctype.ErrAlreadyExists):
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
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
		errors.Is(err, procdesctype.ErrDecMissing):
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
	case errors.Is(err, descimp.ErrDoesNotExist),
		errors.Is(err, descimp.ErrSelfReference),
		errors.Is(err, descimp.ErrImporteeNamespaceMismatch):
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
	default:
		ogenerrors.DefaultErrorHandler(ctx, w, r, err)
	}
}
