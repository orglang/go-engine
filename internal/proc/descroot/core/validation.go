package core

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func (spec DescSpec) Validate() error {
	if spec.Decl != nil && spec.Decl.ImpVars != nil {
		if len(spec.Decl.ImpVars) == 0 {
			return errors.New("an explicit empty import list is not allowed")
		}
		aliases := make(map[string]struct{}, len(spec.Decl.ImpVars))
		for _, item := range spec.Decl.ImpVars {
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
		name, ok := validationTypeName(item)
		if !ok || name == symbol.Zero {
			return errors.New("type edit requires matching non-empty declaration and definition names")
		}
		if item.Def != nil && item.Def.TypeExpr == nil {
			return errors.New("type definition expression is empty")
		}
		if err := addUniqueName(names, name); err != nil {
			return err
		}
	}
	for _, item := range spec.Def.Terms {
		name, ok := validationTermName(item)
		if !ok || name == symbol.Zero {
			return errors.New("term edit requires matching non-empty declaration and definition names")
		}
		if item.Def != nil && item.Def.TermExpr == nil {
			return errors.New("term definition expression is empty")
		}
		if err := addUniqueName(names, name); err != nil {
			return err
		}
	}
	return nil
}

func validationTypeName(spec TypeSpec) (symbol.ADT, bool) {
	if spec.Decl != nil && spec.Def != nil {
		if spec.Decl.TypeName != spec.Def.TypeName {
			return symbol.Zero, false
		}
		return spec.Decl.TypeName, spec.Decl.TypeName != symbol.Zero
	}
	if spec.Decl != nil {
		return spec.Decl.TypeName, spec.Decl.TypeName != symbol.Zero
	}
	if spec.Def != nil {
		return spec.Def.TypeName, spec.Def.TypeName != symbol.Zero
	}
	return symbol.Zero, false
}

func validationTermName(spec TermSpec) (symbol.ADT, bool) {
	if spec.Decl != nil && spec.Def != nil {
		if spec.Decl.TermName != spec.Def.TermName {
			return symbol.Zero, false
		}
		return spec.Decl.TermName, spec.Decl.TermName != symbol.Zero
	}
	if spec.Decl != nil {
		return spec.Decl.TermName, spec.Decl.TermName != symbol.Zero
	}
	if spec.Def != nil {
		return spec.Def.TermName, spec.Def.TermName != symbol.Zero
	}
	return symbol.Zero, false
}

func addUniqueName(names map[string]struct{}, name symbol.ADT) error {
	key := string(name)
	if _, exists := names[key]; exists {
		return fmt.Errorf("duplicate local Type or Term name %q", key)
	}
	names[key] = struct{}{}
	return nil
}
