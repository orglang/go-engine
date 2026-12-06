package adapter

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	coreprog "orglang/go-engine/internal/prog/core"
)

type programAPISpy struct {
	spec  coreprog.Spec
	calls int
	err   error
}

func (s *programAPISpy) Create(spec coreprog.Spec) error {
	s.spec = spec
	s.calls++
	return s.err
}

func TestControllerOgenCreateDescription(t *testing.T) {
	const source = `pool type PoolA { plus (ProcA ProcB) { one } }
proc type ProcA { tensor { one } { plus { @ok { one } @fail { link PoolA } } } }`

	api := &programAPISpy{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, log)

	err := handler.CreateDescription(context.Background(), ogenapi.CreateDescriptionReq{
		Data: strings.NewReader(source),
	})
	if err != nil {
		t.Fatalf("CreateDescription() error = %v", err)
	}
	if api.calls != 1 {
		t.Fatalf("Create() calls = %d, want 1", api.calls)
	}
	if len(api.spec.Pools) != 1 || len(api.spec.Procs) != 1 {
		t.Fatalf("unexpected spec: pools=%d procs=%d", len(api.spec.Pools), len(api.spec.Procs))
	}
}

func TestControllerOgenCreateDescriptionRejectsInvalidSource(t *testing.T) {
	api := &programAPISpy{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := newControllerOgen(api, log)

	err := handler.CreateDescription(context.Background(), ogenapi.CreateDescriptionReq{
		Data: strings.NewReader("unknown type Foo { one }"),
	})
	if err == nil {
		t.Fatal("CreateDescription() error = nil, want parse error")
	}
	if api.calls != 0 {
		t.Fatalf("Create() calls = %d, want 0", api.calls)
	}
}
