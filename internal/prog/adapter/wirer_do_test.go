package adapter

import (
	"testing"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/lib/lf"
	coreprog "orglang/go-engine/internal/prog/core"
)

func TestPackageProvidesDescriptionServiceAndOgenHandler(t *testing.T) {
	injector := do.New(lf.Package, Package)

	if _, err := do.Invoke[coreprog.API](injector); err != nil {
		t.Fatalf("resolve description service: %v", err)
	}
	if _, err := do.Invoke[OgenHandler](injector); err != nil {
		t.Fatalf("resolve Ogen description handler: %v", err)
	}
}
