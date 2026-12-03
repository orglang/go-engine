package adapter

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	termsig "orglang/go-engine/internal/adt/termsig/core"
)

const (
	rootKind int16 = 1
	leafKind int16 = 2
)

type dbtx interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type leafSpec struct {
	TypeID string `json:"type_id"`
	ExprCK int64 `json:"expr_ck"`
	ChnlPH string `json:"chnl_ph"`
}
type rootSpec struct {
	TermName string `json:"term_name"`
	ValExprCKs []int64 `json:"val_expr_cks"`
	ContExprCK int64 `json:"cont_expr_ck"`
}

// Insert stores deduplicated leaf rows and their signature root. table must be
// the fixed, caller-owned proc_term_sigs or pool_term_sigs identifier.
func Insert(ctx context.Context, tx dbtx, table string, rec termsig.Rec) error {
	if table != "proc_term_sigs" && table != "pool_term_sigs" { return fmt.Errorf("invalid signature table %q", table) }
	key, _, err := termsig.ContentKey(rec.TermName, rec.ValExprs, rec.ContExpr)
	if err != nil { return err }
	if key != rec.SigCK { return fmt.Errorf("signature key mismatch: got %d, want %d", rec.SigCK, key) }
	insert := "INSERT INTO "+table+" (sig_ck, kind, spec) VALUES ($1,$2,$3) ON CONFLICT (sig_ck) DO NOTHING"
	insertLeaf := func(v termvar.VarRec) (int64,error) {
		k, _, e := termsig.LeafContentKey(v); if e != nil { return 0,e }
		spec := leafSpec{TypeID:v.TypeID.String(), ExprCK:int64(v.ExprCK), ChnlPH:string(v.ChnlPH)}
		raw,e := json.Marshal(spec); if e != nil { return 0,e }
		if _,e = tx.Exec(ctx,insert,int64(k),leafKind,raw); e != nil { return 0,e }
		var kind int16; var stored []byte
		if e=tx.QueryRow(ctx,"SELECT kind,spec FROM "+table+" WHERE sig_ck=$1",int64(k)).Scan(&kind,&stored); e != nil { return 0,e }
		var actual leafSpec
		if kind != leafKind || json.Unmarshal(stored,&actual)!=nil || actual != spec { return 0,fmt.Errorf("signature leaf content conflict at key %d",k) }
		return int64(k),nil
	}
	values := make([]int64,len(rec.ValExprs))
	for i,v := range rec.ValExprs { values[i],err=insertLeaf(v); if err!=nil{return err} }
	contKey,err := insertLeaf(rec.ContExpr); if err!=nil{return err}
	// The root key is independent of input ordering, and the persisted array is
	// sorted for deterministic reconstruction.
	sortInt64(values)
	raw,err := json.Marshal(rootSpec{TermName:string(rec.TermName),ValExprCKs:values,ContExprCK:contKey}); if err!=nil{return err}
	if _,err=tx.Exec(ctx,insert,int64(rec.SigCK),rootKind,raw); err!=nil{return err}
	var kind int16; var stored []byte
	if err=tx.QueryRow(ctx,"SELECT kind,spec FROM "+table+" WHERE sig_ck=$1",int64(rec.SigCK)).Scan(&kind,&stored); err!=nil{return err}
	var actual rootSpec
	if kind!=rootKind || json.Unmarshal(stored,&actual)!=nil || actual.TermName!=string(rec.TermName) || actual.ContExprCK!=contKey || !equalInt64(actual.ValExprCKs,values) {
		return fmt.Errorf("signature root content conflict at key %d",rec.SigCK)
	}
	return nil
}

// Select reconstructs and verifies one flat signature by its root key.
func Select(ctx context.Context, tx dbtx, table string, key contkey.ADT) (termsig.Rec,error) {
	if table!="proc_term_sigs" && table!="pool_term_sigs" { return termsig.Rec{},fmt.Errorf("invalid signature table %q",table) }
	var kind int16; var raw []byte
	err:=tx.QueryRow(ctx,"SELECT kind,spec FROM "+table+" WHERE sig_ck=$1",int64(key)).Scan(&kind,&raw)
	if err!=nil{return termsig.Rec{},err}
	if kind!=rootKind{return termsig.Rec{},fmt.Errorf("signature %d is not a root node",key)}
	var root rootSpec
	if err=json.Unmarshal(raw,&root);err!=nil{return termsig.Rec{},err}
	if root.TermName=="" || root.ContExprCK==0{return termsig.Rec{},fmt.Errorf("malformed signature root %d",key)}
	readLeaf:=func(k int64)(termvar.VarRec,error){
		var leafKindDB int16; var data []byte
		if e:=tx.QueryRow(ctx,"SELECT kind,spec FROM "+table+" WHERE sig_ck=$1",k).Scan(&leafKindDB,&data);e!=nil{return termvar.VarRec{},e}
		if leafKindDB!=leafKind{return termvar.VarRec{},fmt.Errorf("signature child %d is not a leaf",k)}
		var v leafSpec
		if e:=json.Unmarshal(data,&v);e!=nil{return termvar.VarRec{},e}
		id,e:=identity.ConvertFromString(v.TypeID);if e!=nil{return termvar.VarRec{},e}
		rec:=termvar.VarRec{TypeID:id,ExprCK:contkey.ADT(v.ExprCK),ChnlPH:symbol.ADT(v.ChnlPH)}
		actual,e:=termsig.LeafContentKey(rec);if e!=nil{return termvar.VarRec{},e}
		if int64(actual)!=k{return termvar.VarRec{},fmt.Errorf("signature leaf key mismatch at %d",k)}
		return rec,nil
	}
	values:=make([]termvar.VarRec,len(root.ValExprCKs))
	for i,k:=range root.ValExprCKs { values[i],err=readLeaf(k);if err!=nil{return termsig.Rec{},err} }
	cont,err:=readLeaf(root.ContExprCK);if err!=nil{return termsig.Rec{},err}
	name:=symbol.ADT(root.TermName)
	actual,err:=termsig.NewRec(name,values,cont);if err!=nil{return termsig.Rec{},err}
	if actual.SigCK!=key{return termsig.Rec{},fmt.Errorf("signature root key mismatch: got %d, want %d",actual.SigCK,key)}
	return actual,nil
}

func sortInt64(v []int64) { for i:=1;i<len(v);i++ { for j:=i;j>0 && v[j]<v[j-1];j-- { v[j],v[j-1]=v[j-1],v[j] } } }
func equalInt64(a,b []int64) bool { if len(a)!=len(b){return false}; for i:=range a {if a[i]!=b[i]{return false}}; return true }
