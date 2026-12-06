package adapter

import (
	"context"
	"io"
	"log/slog"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	coreprog "orglang/go-engine/internal/prog/core"
)

type controllerOgen struct {
	api coreprog.API
	log *slog.Logger
}

var _ ogenapi.ProgramHandler = (*controllerOgen)(nil)

func newControllerOgen(api coreprog.API, log *slog.Logger) *controllerOgen {
	return &controllerOgen{api: api, log: log}
}

func (h *controllerOgen) CreateDescription(_ context.Context, req ogenapi.CreateDescriptionReq) error {
	source, err := io.ReadAll(req.Data)
	if err != nil {
		h.log.Error("reading description failed", slog.Any("err", err))
		return err
	}

	ast, err := parseProgram(string(source))
	if err != nil {
		h.log.Error("parsing description failed", slog.Any("parser", "description DSL"))
		return err
	}

	spec, err := programASTToCore(ast)
	if err != nil {
		h.log.Error("converting description failed", slog.Any("ast", ast))
		return err
	}

	if err := h.api.Create(spec); err != nil {
		return err
	}
	return nil
}
