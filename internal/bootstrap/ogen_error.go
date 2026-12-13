package bootstrap

import (
	"context"
	"net/http"

	"orglang/go-engine/internal/app/web/api/errormap"
	"orglang/go-engine/internal/lib/diagnostic"
)

func ogenErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	r = r.WithContext(ctx)
	diagnostic.RecordError(ctx, err)
	diagnostic.WriteProblem(w, r, errormap.Status(err), err.Error())
}
