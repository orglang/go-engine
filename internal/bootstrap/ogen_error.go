package bootstrap

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"

	"orglang/go-engine/internal/adt/descroot"
	pooldescterm "orglang/go-engine/internal/pool/descterm/core"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func ogenErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, descroot.ErrConcurrentModification) ||
		errors.Is(err, pooldescterm.ErrAlreadyExists) ||
		errors.Is(err, pooldesctype.ErrAlreadyExists) ||
		errors.Is(err, procdescterm.ErrAlreadyExists) ||
		errors.Is(err, procdesctype.ErrAlreadyExists) {
		http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
		return
	}

	ogenerrors.DefaultErrorHandler(ctx, w, r, err)
}
