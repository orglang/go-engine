package adapter

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

// OgenTermVarToCore converts an Ogen term variable into its domain representation.
func OgenTermVarToCore(source ogenapi.AnyTermVarSpec) (termvar.VarSpec, error) {
	channel, err := symbol.ConvertFromString(string(source.CommPh))
	if err != nil {
		return termvar.VarSpec{}, err
	}
	typeQN, err := qualsym.ConvertFromString(string(source.TypeQn))
	if err != nil {
		return termvar.VarSpec{}, err
	}
	return termvar.VarSpec{ChnlPH: channel, TypeQN: typeQN}, nil
}

func processDecRecToOgen(rec descterm.DecRec) *ogenapi.ProcTermDeclSnap {
	return &ogenapi.ProcTermDeclSnap{
		TermID:  ogenapi.AnyIdentity(identity.ConvertToString(rec.TermID)),
		DescPtr: processDescPtrToOgen(rec.RootPtr),
		TermQn:  ogenapi.AnyUniqsym(uniqsym.ConvertToString(rec.TermQN)),
		SigCk:   ogenapi.AnyContkey(rec.SigCK),
	}
}

func processDescPtrToOgen(rootPtr descroot.RootPtr) ogenapi.AnyDescRootPtr {
	return ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(rootPtr.DescID)),
		DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(rootPtr.DescRN)),
	}
}

// DefinitionSpecFromOgen converts the Ogen transport model directly to the domain model.
func DefinitionSpecFromOgen(dto ogenapi.ProcDescTermExprSpec) (descterm.ExprSpec, error) {
	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.ProcDescTermCloseSpecProcDescTermExprSpecSum:
		ph, err := symbol.ConvertFromString(string(sum.ProcDescTermCloseSpec.ContPh))
		return descterm.ExprCloseSpec{ContChnlPH: ph}, err
	case ogenapi.ProcDescTermWaitSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermWaitSpec
		ph, err := symbol.ConvertFromString(string(v.ContPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprWaitSpec{ContChnlPH: ph, ContExpr: cont}, err
	case ogenapi.ProcDescTermSendSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermSendSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		val, err := symbol.ConvertFromString(string(v.ValPh))
		return descterm.ExprSendSpec{CommChnlPH: comm, ValChnlPH: val}, err
	case ogenapi.ProcDescTermRecvSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermRecvSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		newPH, err := symbol.ConvertFromString(string(v.NewPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprRecvSpec{CommChnlPH: comm, NewChnlPH: newPH, ContExpr: cont}, err
	case ogenapi.ProcDescTermLabSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermLabSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		label, err := uniqsym.ConvertFromString(string(v.ValLabQn))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprLabSpec{CommChnlPH: comm, ValLabQN: label, ContExpr: cont}, err
	case ogenapi.ProcDescTermCaseSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermCaseSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		matches := make([]descterm.MatchSpec, len(v.MatchExprs))
		for i, match := range v.MatchExprs {
			pat, err := patternExprFromOgen(match.PatExpr)
			if err != nil {
				return nil, fmt.Errorf("case.match_exprs[%d].pat_expr: %w", i, err)
			}
			converted, err := definitionSpecFromOgenPtr(match.ContExpr)
			if err != nil {
				return nil, fmt.Errorf("case.match_exprs[%d].cont_expr: %w", i, err)
			}
			matches[i] = descterm.MatchSpec{PatExpr: pat, ContExpr: converted}
		}
		return descterm.ExprCaseSpec{CommChnlPH: comm, MatchExprs: matches}, nil
	case ogenapi.ProcDescTermLinkSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermLinkSpec
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		if err != nil {
			return nil, err
		}
		x, err := identity.ConvertFromString(string(v.X))
		if err != nil {
			return nil, err
		}
		ys := make([]identity.ADT, len(v.Ys))
		for i, value := range v.Ys {
			ys[i], err = identity.ConvertFromString(string(value))
			if err != nil {
				return nil, fmt.Errorf("ys[%d]: %w", i, err)
			}
		}
		return descterm.ExprLinkSpec{ProcTermQN: qn, X: x, Ys: ys}, nil
	case ogenapi.ProcDescTermFwdSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermFwdSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := symbol.ConvertFromString(string(v.ContPh))
		return descterm.ExprFwdSpec{CommChnlPH: comm, ContChnlPH: cont}, err
	case ogenapi.ProcDescTermCallSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermCallSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		newPH, err := symbol.ConvertFromString(string(v.NewPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		if err != nil {
			return nil, err
		}
		valPHs := make([]symbol.ADT, len(v.ValPhs))
		for i, value := range v.ValPhs {
			valPHs[i], err = symbol.ConvertFromString(string(value))
			if err != nil {
				return nil, fmt.Errorf("val_phs[%d]: %w", i, err)
			}
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprCallSpec{CommChnlPH: comm, NewChnlPH: newPH, ProcTermQN: qn, ValChnlPHs: valPHs, ContExpr: cont}, err
	case ogenapi.ProcDescTermSpawnSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermSpawnSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		if err != nil {
			return nil, err
		}
		newPHs := make([]symbol.ADT, len(v.NewPhs))
		for i, value := range v.NewPhs {
			newPHs[i], err = symbol.ConvertFromString(string(value))
			if err != nil {
				return nil, fmt.Errorf("new_phs[%d]: %w", i, err)
			}
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprSpawnSpec{CommChnlPH: comm, ProcTermQN: qn, NewChnlPHs: newPHs, ContExpr: cont}, err
	case ogenapi.ProcDescTermAcquireSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermAcquireSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcquireSpec{CommChnlPH: comm, ContExpr: cont}, err
	case ogenapi.ProcDescTermAcceptSpecProcDescTermExprSpecSum:
		v := sum.ProcDescTermAcceptSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcceptSpec{CommChnlPH: comm, ContExpr: cont}, err
	case ogenapi.ProcDescTermDetachSpecProcDescTermExprSpecSum:
		comm, err := symbol.ConvertFromString(string(sum.ProcDescTermDetachSpec.CommPh))
		return descterm.ExprDetachSpec{CommChnlPH: comm}, err
	case ogenapi.ProcDescTermReleaseSpecProcDescTermExprSpecSum:
		comm, err := symbol.ConvertFromString(string(sum.ProcDescTermReleaseSpec.CommPh))
		return descterm.ExprReleaseSpec{CommChnlPH: comm}, err
	default:
		return nil, fmt.Errorf("unsupported process Definition kind %q", sum.Type)
	}
}

func definitionSpecFromOgenPtr(dto *ogenapi.ProcDescTermExprSpec) (descterm.ExprSpec, error) {
	if dto == nil {
		return nil, errors.New("nested process Definition expression is required")
	}
	return DefinitionSpecFromOgen(*dto)
}

// DefinitionToOgen converts a domain Definition to the Ogen transport model.
func DefinitionToOgen(spec descterm.DefSpec) (ogenapi.ProcDescTermExprSpec, error) {
	return exprToOgen(spec.TermExpr)
}

func exprToOgen(spec descterm.ExprSpec) (ogenapi.ProcDescTermExprSpec, error) {
	var out ogenapi.ProcDescTermExprSpec
	var sum ogenapi.ProcDescTermExprSpecSum
	child := func(expr descterm.ExprSpec) (*ogenapi.ProcDescTermExprSpec, error) {
		converted, err := exprToOgen(expr)
		if err != nil {
			return nil, err
		}
		return &converted, nil
	}
	switch v := spec.(type) {
	case descterm.ExprCloseSpec:
		sum.SetProcDescTermCloseSpec(ogenapi.ProcDescTermCloseSpec{ContPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ContChnlPH))})
	case descterm.ExprWaitSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcDescTermWaitSpec(ogenapi.ProcDescTermWaitSpec{ContPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ContChnlPH)), ContExpr: cont})
	case descterm.ExprSendSpec:
		sum.SetProcDescTermSendSpec(ogenapi.ProcDescTermSendSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ValPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ValChnlPH))})
	case descterm.ExprRecvSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcDescTermRecvSpec(ogenapi.ProcDescTermRecvSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), NewPh: ogenapi.AnySymbol(symbol.ConvertToString(v.NewChnlPH)), ContExpr: cont})
	case descterm.ExprLabSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcDescTermLabSpec(ogenapi.ProcDescTermLabSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ValLabQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ValLabQN)), ContExpr: cont})
	case descterm.ExprCaseSpec:
		matches := make([]ogenapi.ProcDescTermMatchSpec, len(v.MatchExprs))
		for i, match := range v.MatchExprs {
			pat, err := patternExprToOgen(match.PatExpr)
			if err != nil {
				return out, fmt.Errorf("case.match_exprs[%d].pat_expr: %w", i, err)
			}
			cont, err := exprToOgen(match.ContExpr)
			if err != nil {
				return out, fmt.Errorf("case.match_exprs[%d].cont_expr: %w", i, err)
			}
			matches[i] = ogenapi.ProcDescTermMatchSpec{PatExpr: pat, ContExpr: &cont}
		}
		sum.SetProcDescTermCaseSpec(ogenapi.ProcDescTermCaseSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), MatchExprs: matches})
	case descterm.ExprLinkSpec:
		ys := make([]ogenapi.AnySymbol, len(v.Ys))
		for i, value := range v.Ys {
			ys[i] = ogenapi.AnySymbol(identity.ConvertToString(value))
		}
		sum.SetProcDescTermLinkSpec(ogenapi.ProcDescTermLinkSpec{ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), X: ogenapi.AnySymbol(identity.ConvertToString(v.X)), Ys: ys})
	case descterm.ExprFwdSpec:
		sum.SetProcDescTermFwdSpec(ogenapi.ProcDescTermFwdSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ContChnlPH))})
	case descterm.ExprCallSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		valPHs := make([]ogenapi.AnySymbol, len(v.ValChnlPHs))
		for i, value := range v.ValChnlPHs {
			valPHs[i] = ogenapi.AnySymbol(symbol.ConvertToString(value))
		}
		sum.SetProcDescTermCallSpec(ogenapi.ProcDescTermCallSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), NewPh: ogenapi.AnySymbol(symbol.ConvertToString(v.NewChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ValPhs: valPHs, ContExpr: cont})
	case descterm.ExprSpawnSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		newPHs := make([]ogenapi.AnySymbol, len(v.NewChnlPHs))
		for i, value := range v.NewChnlPHs {
			newPHs[i] = ogenapi.AnySymbol(symbol.ConvertToString(value))
		}
		sum.SetProcDescTermSpawnSpec(ogenapi.ProcDescTermSpawnSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), NewPhs: newPHs, ContExpr: cont})
	case descterm.ExprAcquireSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcDescTermAcquireSpec(ogenapi.ProcDescTermAcquireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: cont})
	case descterm.ExprAcceptSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcDescTermAcceptSpec(ogenapi.ProcDescTermAcceptSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: cont})
	case descterm.ExprDetachSpec:
		sum.SetProcDescTermDetachSpec(ogenapi.ProcDescTermDetachSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	case descterm.ExprReleaseSpec:
		sum.SetProcDescTermReleaseSpec(ogenapi.ProcDescTermReleaseSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	default:
		return out, fmt.Errorf("unsupported process Definition spec %T", spec)
	}
	out.OneOf = sum
	return out, nil
}

func patternExprFromOgen(dto ogenapi.AnyPatternExprSpec) (symbol.ADT, error) {
	switch dto.OneOf.Type {
	case ogenapi.AnyPatternSymbolSpecAnyPatternExprSpecSum:
		return symbol.ConvertFromString(string(dto.OneOf.AnyPatternSymbolSpec.Value))
	default:
		return "", fmt.Errorf("unsupported pattern expression kind %q", dto.OneOf.Type)
	}
}

func patternExprToOgen(pattern symbol.ADT) (ogenapi.AnyPatternExprSpec, error) {
	value, err := symbol.ConvertFromString(string(pattern))
	if err != nil {
		return ogenapi.AnyPatternExprSpec{}, err
	}
	var sum ogenapi.AnyPatternExprSpecSum
	sum.SetAnyPatternSymbolSpec(ogenapi.AnyPatternSymbolSpec{Value: ogenapi.AnySymbol(symbol.ConvertToString(value))})
	return ogenapi.AnyPatternExprSpec{OneOf: sum}, nil
}
