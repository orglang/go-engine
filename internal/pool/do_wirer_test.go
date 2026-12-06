package pool

import (
	"context"
	"testing"

	"github.com/samber/do/v2"

	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	desctermadapter "orglang/go-engine/internal/pool/descterm/adapter"
	descterm "orglang/go-engine/internal/pool/descterm/core"
	desctypeadapter "orglang/go-engine/internal/pool/desctype/adapter"
	desctype "orglang/go-engine/internal/pool/desctype/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
	execevaladapter "orglang/go-engine/internal/pool/execeval/adapter"
	execeval "orglang/go-engine/internal/pool/execeval/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
	"orglang/go-engine/internal/proc"
)

type testTransactor struct{}

func (testTransactor) ExplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}
func (testTransactor) ImplicitTx(context.Context, func(context.Context, tx.Conn) error) error {
	return nil
}

func TestPackageProvidesDescriptorTermPortsAndService(t *testing.T) {
	injector := newTestInjector()
	providers := []struct {
		name string
		call func() error
	}{
		{"pool communication repository", func() error { _, err := do.Invoke[execcomm.Repo](injector); return err }},
		{"pool component-variable repository", func() error { _, err := do.Invoke[execvar.Repo](injector); return err }},
		{"pool execution-evaluation repository", func() error { _, err := do.Invoke[execeval.Repo](injector); return err }},
		{"pool desctype type repository", func() error { _, err := do.Invoke[desctype.TypeRepo](injector); return err }},
		{"pool descriptor-term declaration repository", func() error { _, err := do.Invoke[descterm.DecRepo](injector); return err }},
		{"pool descriptor-term signature repository", func() error { _, err := do.Invoke[descterm.SigRepo](injector); return err }},
		{"pool descriptor-term definition repository", func() error { _, err := do.Invoke[descterm.DefRepo](injector); return err }},
		{"pool descriptor-term expression repository", func() error { _, err := do.Invoke[descterm.ExprRepo](injector); return err }},
		{"pool descriptor-term service", func() error { _, err := do.Invoke[descterm.API](injector); return err }},
		{"pool desctype service", func() error { _, err := do.Invoke[desctype.API](injector); return err }},
		{"pool execution-evaluation service", func() error { _, err := do.Invoke[execeval.API](injector); return err }},
		{"pool execution-evaluation broker subscription", func() error { return execevaladapter.SubscribeBroker(injector) }},
	}
	for _, provider := range providers {
		t.Run(provider.name, func(t *testing.T) {
			if err := provider.call(); err != nil {
				t.Fatalf("resolve provider: %v", err)
			}
		})
	}
}

func TestPackageProvidesUnifiedDescriptorTermController(t *testing.T) {
	injector := newTestInjector()
	if _, err := do.Invoke[desctermadapter.GeneratedController](injector); err != nil {
		t.Fatalf("resolve descriptor-term controller: %v", err)
	}
	if _, err := do.Invoke[desctypeadapter.GeneratedController](injector); err != nil {
		t.Fatalf("resolve type-definition controller: %v", err)
	}
	if _, err := do.Invoke[execevaladapter.Controller](injector); err != nil {
		t.Fatalf("resolve execution-evaluation controller: %v", err)
	}
}

func newTestInjector() do.Injector {
	return do.New(
		lf.Package,
		do.Package(func(i do.Injector) { do.ProvideValue[tx.Transactor](i, testTransactor{}) }),
		proc.Package,
		Package,
	)
}
