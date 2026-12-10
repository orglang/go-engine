package core

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// Validate checks the structural invariants of a Description edit specification.
// State-dependent references and ownership are validated by EditDesc.
func (spec DescSpec) Validate() error {
	if spec.Decl != nil && spec.Decl.Imports != nil {
		if len(spec.Decl.Imports) == 0 {
			return errors.New("an explicit empty import list is not allowed")
		}
		aliases := make(map[string]struct{}, len(spec.Decl.Imports))
		for _, item := range spec.Decl.Imports {
			if item.DescNS == (uniqsym.ADT{}) {
				return errors.New("imported Description namespace is empty")
			}
			if item.AliasName == symbol.Zero {
				return errors.New("import alias is empty")
			}
			alias := string(item.AliasName)
			if _, exists := aliases[alias]; exists {
				return fmt.Errorf("duplicate import alias %q", alias)
			}
			aliases[alias] = struct{}{}
		}
	}

	if spec.Def == nil {
		return nil
	}
	if spec.Def.Types != nil && len(spec.Def.Types) == 0 {
		return errors.New("an explicit empty Type collection is not allowed")
	}
	if spec.Def.Terms != nil && len(spec.Def.Terms) == 0 {
		return errors.New("an explicit empty Term collection is not allowed")
	}

	names := make(map[string]struct{}, len(spec.Def.Types)+len(spec.Def.Terms))
	for _, item := range spec.Def.Types {
		name, ok := typeSpecName(item)
		if !ok || name == symbol.Zero {
			return errors.New("Type edit requires matching non-empty Declaration and Definition names")
		}
		if item.Def != nil && item.Def.TypeExpr == nil {
			return errors.New("Type Definition expression is empty")
		}
		if err := addUniqueName(names, name); err != nil {
			return err
		}
	}
	for _, item := range spec.Def.Terms {
		name, ok := termSpecName(item)
		if !ok || name == symbol.Zero {
			return errors.New("Term edit requires matching non-empty Declaration and Definition names")
		}
		if item.Def != nil && item.Def.TermExpr == nil {
			return errors.New("Term Definition expression is empty")
		}
		if err := addUniqueName(names, name); err != nil {
			return err
		}
	}
	return nil
}

func addUniqueName(names map[string]struct{}, name symbol.ADT) error {
	key := string(name)
	if _, exists := names[key]; exists {
		return fmt.Errorf("duplicate local Type or Term name %q", key)
	}
	names[key] = struct{}{}
	return nil
}

// Keep the declaration model dependency explicit in this validation boundary.
var _ = descroot.VarSpec{}
