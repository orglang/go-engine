package adapter

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

// DefinitionToGenerated converts a persisted process Definition to its public TypeSpec DTO.
func DefinitionToGenerated(def descterm.DefSpec) (webapi.ProcTermDefinitionSpec, error) {
	return exprToGenerated(def.TermExpr)
}

func exprToGenerated(spec descterm.ExprSpec) (webapi.ProcTermDefinitionSpec, error) {
	var out webapi.ProcTermDefinitionSpec

	switch s := spec.(type) {
	case descterm.ExprCloseSpec:
		return out, out.FromProcTermDefCloseSpec(webapi.ProcTermDefCloseSpec{ContPh: symbol.ConvertToString(s.ContChnlPH)})
	case descterm.ExprWaitSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromProcTermDefWaitSpec(webapi.ProcTermDefWaitSpec{ContPh: symbol.ConvertToString(s.ContChnlPH), ContExpr: cont})
	case descterm.ExprSendSpec:
		return out, out.FromProcTermDefSendSpec(webapi.ProcTermDefSendSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ValPh: symbol.ConvertToString(s.ValChnlPH)})
	case descterm.ExprRecvSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromProcTermDefRecvSpec(webapi.ProcTermDefRecvSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), NewPh: symbol.ConvertToString(s.NewChnlPH), ContExpr: cont})
	case descterm.ExprLabSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromProcTermDefLabSpec(webapi.ProcTermDefLabSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ValLabQn: uniqsym.ConvertToString(s.ValLabQN), ContExpr: cont})
	case descterm.ExprCaseSpec:
		branches := make(map[string]webapi.ProcTermDefinitionSpec, len(s.ContExprs))
		for label, child := range s.ContExprs {
			cont, err := exprToGenerated(child)
			if err != nil {
				return out, err
			}
			branches[uniqsym.ConvertToString(label)] = cont
		}
		return out, out.FromProcTermDefCaseSpec(webapi.ProcTermDefCaseSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ContExps: branches})
	case descterm.ExprLinkSpec:
		ys := make([]string, len(s.Ys))
		for i, y := range s.Ys {
			ys[i] = identity.ConvertToString(y)
		}
		return out, out.FromProcTermDefLinkSpec(webapi.ProcTermDefLinkSpec{ProcQn: uniqsym.ConvertToString(s.ProcTermQN), X: identity.ConvertToString(s.X), Ys: ys})
	case descterm.ExprFwdSpec:
		return out, out.FromProcTermDefFwdSpec(webapi.ProcTermDefFwdSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ContPh: symbol.ConvertToString(s.ContChnlPH)})
	case descterm.ExprCallSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		chs := make([]string, len(s.ValChnlPHs))
		for i, ch := range s.ValChnlPHs {
			chs[i] = symbol.ConvertToString(ch)
		}
		return out, out.FromProcTermDefCallSpec(webapi.ProcTermDefCallSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), NewPh: symbol.ConvertToString(s.NewChnlPH), ProcQn: uniqsym.ConvertToString(s.ProcTermQN), ValPhs: chs, ContExpr: cont})
	case descterm.ExprSpawnSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		chs := make([]string, len(s.NewChnlPHs))
		for i, ch := range s.NewChnlPHs {
			chs[i] = symbol.ConvertToString(ch)
		}
		return out, out.FromProcTermDefSpawnSpec(webapi.ProcTermDefSpawnSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ProcQn: uniqsym.ConvertToString(s.ProcTermQN), NewPhs: chs, ContExpr: cont})
	case descterm.ExprAcquireSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromProcTermDefAcquireSpec(webapi.ProcTermDefAcquireSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ContExpr: cont})
	case descterm.ExprAcceptSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromProcTermDefAcceptSpec(webapi.ProcTermDefAcceptSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ContExpr: cont})
	case descterm.ExprDetachSpec:
		return out, out.FromProcTermDefDetachSpec(webapi.ProcTermDefDetachSpec{CommPh: symbol.ConvertToString(s.CommChnlPH)})
	case descterm.ExprReleaseSpec:
		return out, out.FromProcTermDefReleaseSpec(webapi.ProcTermDefReleaseSpec{CommPh: symbol.ConvertToString(s.CommChnlPH)})
	default:
		return out, fmt.Errorf("unsupported process Definition spec %T", spec)
	}
}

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

func processDecRecToOgen(rec descterm.DecRec) *ogenapi.ProcDecSnap {
	return &ogenapi.ProcDecSnap{
		TermID:  ogenapi.AnyIdentity(identity.ConvertToString(rec.TermID)),
		DescPtr: processDescRefToOgen(rec.RootPtr),
		TermQn:  ogenapi.AnyUniqsym(uniqsym.ConvertToString(rec.TermQN)),
		SigCk:   ogenapi.AnyContkey(rec.SigCK),
	}
}

func processDescRefToOgen(rootPtr descroot.RootPtr) ogenapi.AnyDescRootPtr {
	return ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(rootPtr.DescID)),
		DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(rootPtr.DescRN)),
	}
}

// DefinitionSpecFromOgen converts the Ogen transport model directly to the domain model.
func DefinitionSpecFromOgen(dto ogenapi.ProcTermDefinitionSpec) (descterm.ExprSpec, error) {
	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.ProcTermDefCloseSpecProcTermDefinitionSpecSum:
		ph, err := symbol.ConvertFromString(string(sum.ProcTermDefCloseSpec.ContPh))
		return descterm.ExprCloseSpec{ContChnlPH: ph}, err
	case ogenapi.ProcTermDefWaitSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefWaitSpec
		ph, err := symbol.ConvertFromString(string(v.ContPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprWaitSpec{ContChnlPH: ph, ContExpr: cont}, err
	case ogenapi.ProcTermDefSendSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefSendSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		val, err := symbol.ConvertFromString(string(v.ValPh))
		return descterm.ExprSendSpec{CommChnlPH: comm, ValChnlPH: val}, err
	case ogenapi.ProcTermDefRecvSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefRecvSpec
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
	case ogenapi.ProcTermDefLabSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefLabSpec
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
	case ogenapi.ProcTermDefCaseSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefCaseSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		branches := make(map[uniqsym.ADT]descterm.ExprSpec, len(v.ContExps))
		for label, child := range v.ContExps {
			qn, err := uniqsym.ConvertFromString(label)
			if err != nil {
				return nil, fmt.Errorf("case label %q: %w", label, err)
			}
			converted, err := DefinitionSpecFromOgen(child)
			if err != nil {
				return nil, fmt.Errorf("case branch %q: %w", label, err)
			}
			branches[qn] = converted
		}
		return descterm.ExprCaseSpec{CommChnlPH: comm, ContExprs: branches}, nil
	case ogenapi.ProcTermDefLinkSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefLinkSpec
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
	case ogenapi.ProcTermDefFwdSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefFwdSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := symbol.ConvertFromString(string(v.ContPh))
		return descterm.ExprFwdSpec{CommChnlPH: comm, ContChnlPH: cont}, err
	case ogenapi.ProcTermDefCallSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefCallSpec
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
	case ogenapi.ProcTermDefSpawnSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefSpawnSpec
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
	case ogenapi.ProcTermDefAcquireSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefAcquireSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcquireSpec{CommChnlPH: comm, ContExpr: cont}, err
	case ogenapi.ProcTermDefAcceptSpecProcTermDefinitionSpecSum:
		v := sum.ProcTermDefAcceptSpec
		comm, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcceptSpec{CommChnlPH: comm, ContExpr: cont}, err
	case ogenapi.ProcTermDefDetachSpecProcTermDefinitionSpecSum:
		comm, err := symbol.ConvertFromString(string(sum.ProcTermDefDetachSpec.CommPh))
		return descterm.ExprDetachSpec{CommChnlPH: comm}, err
	case ogenapi.ProcTermDefReleaseSpecProcTermDefinitionSpecSum:
		comm, err := symbol.ConvertFromString(string(sum.ProcTermDefReleaseSpec.CommPh))
		return descterm.ExprReleaseSpec{CommChnlPH: comm}, err
	default:
		return nil, fmt.Errorf("unsupported process Definition kind %q", sum.Type)
	}
}

func definitionSpecFromOgenPtr(dto *ogenapi.ProcTermDefinitionSpec) (descterm.ExprSpec, error) {
	if dto == nil {
		return nil, errors.New("nested process Definition expression is required")
	}
	return DefinitionSpecFromOgen(*dto)
}

// DefinitionToOgen converts a domain Definition to the Ogen transport model.
func DefinitionToOgen(spec descterm.DefSpec) (ogenapi.ProcTermDefinitionSpec, error) {
	return exprToOgen(spec.TermExpr)
}

func exprToOgen(spec descterm.ExprSpec) (ogenapi.ProcTermDefinitionSpec, error) {
	var out ogenapi.ProcTermDefinitionSpec
	var sum ogenapi.ProcTermDefinitionSpecSum
	child := func(expr descterm.ExprSpec) (*ogenapi.ProcTermDefinitionSpec, error) {
		converted, err := exprToOgen(expr)
		if err != nil {
			return nil, err
		}
		return &converted, nil
	}
	switch v := spec.(type) {
	case descterm.ExprCloseSpec:
		sum.SetProcTermDefCloseSpec(ogenapi.ProcTermDefCloseSpec{ContPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ContChnlPH))})
	case descterm.ExprWaitSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcTermDefWaitSpec(ogenapi.ProcTermDefWaitSpec{ContPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ContChnlPH)), ContExpr: cont})
	case descterm.ExprSendSpec:
		sum.SetProcTermDefSendSpec(ogenapi.ProcTermDefSendSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ValPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ValChnlPH))})
	case descterm.ExprRecvSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcTermDefRecvSpec(ogenapi.ProcTermDefRecvSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), NewPh: ogenapi.AnySymbol(symbol.ConvertToString(v.NewChnlPH)), ContExpr: cont})
	case descterm.ExprLabSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcTermDefLabSpec(ogenapi.ProcTermDefLabSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ValLabQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ValLabQN)), ContExpr: cont})
	case descterm.ExprCaseSpec:
		branches := make(ogenapi.ProcTermDefCaseSpecContExps, len(v.ContExprs))
		labels := make([]uniqsym.ADT, 0, len(v.ContExprs))
		for label := range v.ContExprs {
			labels = append(labels, label)
		}
		slices.SortFunc(labels, func(a, b uniqsym.ADT) int {
			return strings.Compare(uniqsym.ConvertToString(a), uniqsym.ConvertToString(b))
		})
		for _, label := range labels {
			converted, err := exprToOgen(v.ContExprs[label])
			if err != nil {
				return out, fmt.Errorf("case branch %q: %w", label, err)
			}
			branches[uniqsym.ConvertToString(label)] = converted
		}
		sum.SetProcTermDefCaseSpec(ogenapi.ProcTermDefCaseSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExps: branches})
	case descterm.ExprLinkSpec:
		ys := make([]ogenapi.AnySymbol, len(v.Ys))
		for i, value := range v.Ys {
			ys[i] = ogenapi.AnySymbol(identity.ConvertToString(value))
		}
		sum.SetProcTermDefLinkSpec(ogenapi.ProcTermDefLinkSpec{ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), X: ogenapi.AnySymbol(identity.ConvertToString(v.X)), Ys: ys})
	case descterm.ExprFwdSpec:
		sum.SetProcTermDefFwdSpec(ogenapi.ProcTermDefFwdSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ContChnlPH))})
	case descterm.ExprCallSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		valPHs := make([]ogenapi.AnySymbol, len(v.ValChnlPHs))
		for i, value := range v.ValChnlPHs {
			valPHs[i] = ogenapi.AnySymbol(symbol.ConvertToString(value))
		}
		sum.SetProcTermDefCallSpec(ogenapi.ProcTermDefCallSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), NewPh: ogenapi.AnySymbol(symbol.ConvertToString(v.NewChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ValPhs: valPHs, ContExpr: cont})
	case descterm.ExprSpawnSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		newPHs := make([]ogenapi.AnySymbol, len(v.NewChnlPHs))
		for i, value := range v.NewChnlPHs {
			newPHs[i] = ogenapi.AnySymbol(symbol.ConvertToString(value))
		}
		sum.SetProcTermDefSpawnSpec(ogenapi.ProcTermDefSpawnSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), NewPhs: newPHs, ContExpr: cont})
	case descterm.ExprAcquireSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcTermDefAcquireSpec(ogenapi.ProcTermDefAcquireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: cont})
	case descterm.ExprAcceptSpec:
		cont, err := child(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetProcTermDefAcceptSpec(ogenapi.ProcTermDefAcceptSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: cont})
	case descterm.ExprDetachSpec:
		sum.SetProcTermDefDetachSpec(ogenapi.ProcTermDefDetachSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	case descterm.ExprReleaseSpec:
		sum.SetProcTermDefReleaseSpec(ogenapi.ProcTermDefReleaseSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	default:
		return out, fmt.Errorf("unsupported process Definition spec %T", spec)
	}
	out.OneOf = sum
	return out, nil
}
