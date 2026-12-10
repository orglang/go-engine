package adapter

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	webapi "orglang/go-engine/internal/app/web/api"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

// GeneratedController is the generated process-execution HTTP port.
type GeneratedController interface {
	webapi.ServerInterface
}

// Server-side primary adapter
type controllerEcho struct {
	webapi.ServerInterface
	api execeval.API
	log *slog.Logger
}

var _ webapi.ServerInterface = (*controllerEcho)(nil)
var _ GeneratedController = (*controllerEcho)(nil)

func newControllerEcho(a execeval.API, l *slog.Logger) *controllerEcho {
	return &controllerEcho{api: a, log: l}
}

func (h *controllerEcho) GetProcessExecution(c *echo.Context, id string, params webapi.GetProcessExecutionParams) error {
	rootID, err := identity.ConvertFromString(id)
	if err != nil {
		h.log.Error("conversion failed", slog.Any("id", id), slog.Any("err", err))
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	ref := execroot.RootRef{ExecID: rootID}
	if params.Rn != nil {
		ref.ExecRN = seqnum.ConvertFromInt(*params.Rn)
	}
	snap, err := h.api.RetrieveSnap(c.Request().Context(), ref)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, EvalSnapToGenerated(snap))
}
