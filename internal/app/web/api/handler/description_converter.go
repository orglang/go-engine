package handler

import (
	"fmt"

	"orglang/go-engine/internal/adt/impvar"
	"orglang/go-engine/internal/adt/descroot"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	poolroot "orglang/go-engine/internal/pool/descroot/core"
	poolterma "orglang/go-engine/internal/pool/descterm/adapter"
	poolterm "orglang/go-engine/internal/pool/descterm/core"
	pooltypea "orglang/go-engine/internal/pool/desctype/adapter"
	procroot "orglang/go-engine/internal/proc/descroot/core"
	procterma "orglang/go-engine/internal/proc/descterm/adapter"
	procterm "orglang/go-engine/internal/proc/descterm/core"
	proctypea "orglang/go-engine/internal/proc/desctype/adapter"
)

func poolDescSpecFromOgen(req *ogenapi.PoolEditDescriptionRequest, params ogenapi.EditPoolDescriptionParams) (descroot.RootRef, poolroot.DescSpec, error) {
	ns, err := uniqsym.ConvertFromString(string(params.Ns))
	if err != nil {
		return descroot.RootRef{}, poolroot.DescSpec{}, err
	}
	ref := descroot.RootRef{DescNS: ns, DescRN: seqnum.ADT(params.Rn)}
	spec := poolroot.DescSpec{}
	if req.Decl.IsSet() {
		decl := req.Decl.Value
		spec.Decl = &descroot.DeclSpec{}
		if decl.DescNs.IsSet() {
			declNS, err := uniqsym.ConvertFromString(string(decl.DescNs.Value))
			if err != nil {
				return ref, spec, err
			}
			spec.Decl.DescNS = declNS
		}
		if decl.ImpVars != nil {
			spec.Decl.ImpVars = make([]impvar.VarSpec, len(decl.ImpVars))
			for i, item := range decl.ImpVars {
				importNS, err := uniqsym.ConvertFromString(string(item.DescNs))
				if err != nil {
					return ref, spec, fmt.Errorf("decl.imp_vars[%d].desc_ns: %w", i, err)
				}
				alias, err := symbol.ConvertFromString(string(item.AliasName))
				if err != nil {
					return ref, spec, fmt.Errorf("decl.imp_vars[%d].alias_name: %w", i, err)
				}
				spec.Decl.ImpVars[i] = impvar.VarSpec{DescNS: importNS, AliasName: alias}
			}
		}
	}
	if req.Def.IsSet() {
		def := req.Def.Value
		spec.Def = &poolroot.DefSpec{}
		if def.Types != nil {
			spec.Def.Types = make([]poolroot.TypeSpec, len(def.Types))
		}
		if def.Terms != nil {
			spec.Def.Terms = make([]poolroot.TermSpec, len(def.Terms))
		}
		for i, item := range def.Types {
			var converted poolroot.TypeSpec
			if item.Decl.IsSet() {
				sig, err := pooltypea.OgenTypeSigToCore(item.Decl.Value)
				if err != nil {
					return ref, spec, fmt.Errorf("types[%d].decl: %w", i, err)
				}
				converted.Decl = &sig
			}
			if item.Def != nil {
				value, err := pooltypea.TypeDefinitionSpecFromOgen(*item.Def)
				if err != nil {
					return ref, spec, fmt.Errorf("types[%d].def: %w", i, err)
				}
				converted.Def = &value
			}
			spec.Def.Types[i] = converted
		}
		for i, item := range def.Terms {
			name, err := symbol.ConvertFromString(string(item.TermName))
			if err != nil {
				return ref, spec, fmt.Errorf("terms[%d].term_name: %w", i, err)
			}
			converted := poolroot.TermSpec{}
			if item.Decl.IsSet() {
				dto := item.Decl.Value
				declName, err := symbol.ConvertFromString(string(dto.TermName))
				if err != nil {
					return ref, spec, fmt.Errorf("terms[%d].decl.term_name: %w", i, err)
				}
				if declName != name {
					return ref, spec, fmt.Errorf("terms[%d]: term_name does not match declaration", i)
				}
				liability, err := poolterma.OgenTermVarToCore(dto.LiabVar)
				if err != nil {
					return ref, spec, fmt.Errorf("terms[%d].decl.liab_var: %w", i, err)
				}
				assets := make([]termvar.VarSpec, len(dto.AssetVars))
				for j, asset := range dto.AssetVars {
					assets[j], err = poolterma.OgenTermVarToCore(asset)
					if err != nil {
						return ref, spec, fmt.Errorf("terms[%d].decl.asset_vars[%d]: %w", i, j, err)
					}
				}
				sig := termsig.SigSpec{TermName: name, LiabVar: liability, AssetVars: assets}
				converted.Decl = &sig
			}
			if item.Def != nil {
				expr, err := poolterma.DefinitionSpecFromOgen(*item.Def)
				if err != nil {
					return ref, spec, fmt.Errorf("terms[%d].def: %w", i, err)
				}
				converted.Def = &poolterm.DefSpec{TermName: name, TermExpr: expr}
			}
			spec.Def.Terms[i] = converted
		}
	}
	return ref, spec, nil
}

func procDescSpecFromOgen(req *ogenapi.ProcEditDescriptionRequest, params ogenapi.EditProcDescriptionParams) (descroot.RootRef, procroot.DescSpec, error) {
	ns, err := uniqsym.ConvertFromString(string(params.Ns))
	if err != nil {
		return descroot.RootRef{}, procroot.DescSpec{}, err
	}
	ref := descroot.RootRef{DescNS: ns, DescRN: seqnum.ADT(params.Rn)}
	spec := procroot.DescSpec{}
	if req.Decl.IsSet() {
		decl := req.Decl.Value
		spec.Decl = &descroot.DeclSpec{}
		if decl.DescNs.IsSet() {
			declNS, err := uniqsym.ConvertFromString(string(decl.DescNs.Value))
			if err != nil {
				return ref, spec, err
			}
			spec.Decl.DescNS = declNS
		}
		if decl.ImpVars != nil {
			spec.Decl.ImpVars = make([]impvar.VarSpec, len(decl.ImpVars))
			for i, item := range decl.ImpVars {
				importNS, err := uniqsym.ConvertFromString(string(item.DescNs))
				if err != nil {
					return ref, spec, fmt.Errorf("decl.imp_vars[%d].desc_ns: %w", i, err)
				}
				alias, err := symbol.ConvertFromString(string(item.AliasName))
				if err != nil {
					return ref, spec, fmt.Errorf("decl.imp_vars[%d].alias_name: %w", i, err)
				}
				spec.Decl.ImpVars[i] = impvar.VarSpec{DescNS: importNS, AliasName: alias}
			}
		}
	}
	if req.Def.IsSet() {
		def := req.Def.Value
		spec.Def = &procroot.DefSpec{}
		if def.Types != nil {
			spec.Def.Types = make([]procroot.TypeSpec, len(def.Types))
		}
		if def.Terms != nil {
			spec.Def.Terms = make([]procroot.TermSpec, len(def.Terms))
		}
		for i, item := range def.Types {
			var converted procroot.TypeSpec
			if item.Decl.IsSet() {
				sig, err := proctypea.OgenProcTypeSigToCore(item.Decl.Value)
				if err != nil {
					return ref, spec, fmt.Errorf("types[%d].decl: %w", i, err)
				}
				converted.Decl = &sig
			}
			if item.Def != nil {
				value, err := proctypea.TypeDefinitionSpecFromOgen(*item.Def)
				if err != nil {
					return ref, spec, fmt.Errorf("types[%d].def: %w", i, err)
				}
				converted.Def = &value
			}
			spec.Def.Types[i] = converted
		}
		for i, item := range def.Terms {
			name, err := symbol.ConvertFromString(string(item.TermName))
			if err != nil {
				return ref, spec, fmt.Errorf("terms[%d].term_name: %w", i, err)
			}
			converted := procroot.TermSpec{}
			if item.Decl.IsSet() {
				sig, err := procterma.OgenProcTermSigToCore(ogenapi.ProcCreateTermDeclarationRequest{TermName: item.Decl.Value.TermName, LiabVar: item.Decl.Value.LiabVar, AssetVars: item.Decl.Value.AssetVars})
				if err != nil {
					return ref, spec, fmt.Errorf("terms[%d].decl: %w", i, err)
				}
				if sig.TermName != name {
					return ref, spec, fmt.Errorf("terms[%d]: term_name does not match declaration", i)
				}
				converted.Decl = &sig
			}
			if item.Def != nil {
				expr, err := procterma.DefinitionSpecFromOgen(*item.Def)
				if err != nil {
					return ref, spec, fmt.Errorf("terms[%d].def: %w", i, err)
				}
				converted.Def = &procterm.DefSpec{TermName: name, TermExpr: expr}
			}
			spec.Def.Terms[i] = converted
		}
	}
	return ref, spec, nil
}
