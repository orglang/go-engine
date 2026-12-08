package core

import (
	"context"
	"errors"
	"fmt"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func NewService(
	rootRepo descroot.Repo,
	importRepo descimp.Repo,
	typeAPI desctype.TxAPI,
	termAPI descterm.TxAPI,
	transactor tx.Transactor,
) API {
	return &service{
		rootRepo: rootRepo, importRepo: importRepo,
		importService: descimp.NewService(rootRepo),
		typeAPI: typeAPI, termAPI: termAPI, transactor: transactor,
	}
}

var _ API = (*service)(nil)

func (s *service) CreateDescription(ctx context.Context, spec CreateDescriptionSpec) (descroot.RootRef, error) {
	if err := validateNames(spec); err != nil {
		return descroot.RootRef{}, err
	}

	rootRef := descroot.New()
	err := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		rootRec := descroot.RootRec{DescRef: rootRef, DescNS: spec.DescNS}
		if err := s.rootRepo.AddRec(txCtx, conn, rootRec); err != nil {
			return fmt.Errorf("create Description root: %w", err)
		}

		for _, importSpec := range spec.Imports {
			importRec, err := s.importService.Create(txCtx, conn, rootRec, importSpec)
			if err != nil {
				return fmt.Errorf("create Description import %q: %w", importSpec.AliasName, err)
			}
			if err := s.importRepo.AddImportRec(txCtx, conn, importRec); err != nil {
				return fmt.Errorf("persist Description import %q: %w", importSpec.AliasName, err)
			}
		}

		// Type Definitions retain the existing Core precondition that a Type
		// Declaration already exists. The caller's slice order is immaterial.
		for _, declaration := range spec.TypeDeclarations {
			if _, err := s.typeAPI.CreateDecInTx(txCtx, conn, rootRef, declaration); err != nil {
				return fmt.Errorf("create Type Declaration %q: %w", declaration.TypeName, err)
			}
		}
		for _, definition := range spec.TypeDefinitions {
			if _, err := s.typeAPI.CreateDefInTx(txCtx, conn, rootRef, definition.Name, definition.Expr); err != nil {
				return fmt.Errorf("create Type Definition %q: %w", definition.Name, err)
			}
		}

		// Term Definitions can exist without Declarations. Creating them first
		// also lets a later Declaration attach to the same logical Term.
		for _, definition := range spec.TermDefinitions {
			if _, err := s.termAPI.CreateDefInTx(txCtx, conn, rootRef, definition.Name, definition.Expr); err != nil {
				return fmt.Errorf("create Term Definition %q: %w", definition.Name, err)
			}
		}
		for _, declaration := range spec.TermDeclarations {
			if _, err := s.termAPI.CreateDecInTx(txCtx, conn, rootRef, declaration); err != nil {
				return fmt.Errorf("create Term Declaration %q: %w", declaration.TermName, err)
			}
		}
		return nil
	})
	if err != nil {
		return descroot.RootRef{}, err
	}
	return rootRef, nil
}

func validateNames(spec CreateDescriptionSpec) error {
	typeNames := make(map[symbol.ADT]struct{})
	termNames := make(map[symbol.ADT]struct{})
	importNames := make(map[symbol.ADT]struct{})

	for _, declaration := range spec.TypeDeclarations {
		if declaration.TypeName == symbol.Zero {
			return errors.New("empty Type name")
		}
		typeNames[declaration.TypeName] = struct{}{}
	}
	for _, definition := range spec.TypeDefinitions {
		if definition.Name == symbol.Zero {
			return errors.New("empty Type Definition name")
		}
		typeNames[definition.Name] = struct{}{}
	}
	for _, declaration := range spec.TermDeclarations {
		if declaration.TermName == symbol.Zero {
			return errors.New("empty Term name")
		}
		termNames[declaration.TermName] = struct{}{}
	}
	for _, definition := range spec.TermDefinitions {
		if definition.Name == symbol.Zero {
			return errors.New("empty Term Definition name")
		}
		termNames[definition.Name] = struct{}{}
	}
	for name := range typeNames {
		if _, exists := termNames[name]; exists {
			return fmt.Errorf("type and term names must be unique within a description: %q", name)
		}
	}
	for _, importSpec := range spec.Imports {
		if importSpec.AliasName == symbol.Zero {
			return errors.New("empty description import alias")
		}
		if _, exists := importNames[importSpec.AliasName]; exists {
			return fmt.Errorf("duplicate description import alias %q", importSpec.AliasName)
		}
		if _, exists := typeNames[importSpec.AliasName]; exists {
			return fmt.Errorf("description import alias %q collides with a local Type", importSpec.AliasName)
		}
		if _, exists := termNames[importSpec.AliasName]; exists {
			return fmt.Errorf("description import alias %q collides with a local Term", importSpec.AliasName)
		}
		importNames[importSpec.AliasName] = struct{}{}
	}
	return nil
}
