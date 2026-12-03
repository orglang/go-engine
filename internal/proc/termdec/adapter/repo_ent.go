package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc/ent"
	termdec "orglang/go-engine/internal/proc/termdec/core"
)

type daoEnt struct { client *ent.Client; log *slog.Logger }

func NewDaoEnt(client *ent.Client, log *slog.Logger) termdec.Repo { return &daoEnt{client:client,log:log} }

func (dao *daoEnt) AddRec(ctx context.Context, conn tx.Conn, rec termdec.DecRec) error {
	if err:=insertTermSig(ctx,conn,rec.Sig);err!=nil{return err}
	const insert = `INSERT INTO proc_term_decs (term_id,desc_id,sig_ck) VALUES ($1,$2,$3)`
	if _,err:=conn.Pgx.Exec(ctx,insert,rec.TermID.String(),rec.DescRef.DescID.String(),int64(rec.Sig.SigCK));err!=nil{
		if ok,e:=classifyPGError(err,termdec.ErrAlreadyExists);ok{return e}; return err
	}
	const bind = `INSERT INTO proc_desc_binds (desc_qn,desc_id,kind) VALUES ($1,$2,2)`
	if _,err:=conn.Pgx.Exec(ctx,bind,uniqsym.ConvertToString(rec.TermQN),rec.TermID.String());err!=nil{
		if ok,e:=classifyPGError(err,termdec.ErrAlreadyExists);ok{return e};return err
	}
	dao.log.Log(ctx,lf.LevelTrace,"term declaration insertion succeeded",slog.Any("termID",rec.TermID),slog.Any("sigCK",rec.Sig.SigCK))
	return nil
}

func (dao *daoEnt) GetSnap(ctx context.Context, conn tx.Conn, id identity.ADT) (termdec.DecSnap,error) {
	dto,err:=pgx.CollectExactlyOneRow(mustQueryRows(ctx,conn,selectByID,id.String()),pgx.RowToStructByName[DecSnap])
	if err!=nil{return termdec.DecSnap{},err}
	sig,err:=selectTermSig(ctx,conn,dto.SigCK);if err!=nil{return termdec.DecSnap{},err}
	descID,err:=identity.ConvertFromString(dto.DescID);if err!=nil{return termdec.DecSnap{},err}
	termID,err:=identity.ConvertFromString(dto.TermID);if err!=nil{return termdec.DecSnap{},err}
	return termdec.DecSnap{TermID:termID,DescRef:descroot.RootRef{DescID:descID,DescRN:seqnum.ConvertFromInt(dto.DescRN)},LiabVar:sig.ContExpr,AssetVars:sig.ValExprs},nil
}

func mustQueryRows(ctx context.Context,conn tx.Conn,query string,args ...any) pgx.Rows {
	rows,err:=conn.Pgx.Query(ctx,query,args...)
	if err!=nil { return errorRows{err:err} }
	return rows
}
type errorRows struct{err error}
func (r errorRows) Close(){}
func (r errorRows) Err()error{return r.err}
func (r errorRows) CommandTag()pgconn.CommandTag{return pgconn.CommandTag{}}
func (r errorRows) FieldDescriptions()[]pgconn.FieldDescription{return nil}
func (r errorRows) Next()bool{return false}
func (r errorRows) Scan(...any)error{return r.err}
func (r errorRows) Values()([]any,error){return nil,r.err}
func (r errorRows) RawValues()[][]byte{return nil}
func (r errorRows) Conn() *pgx.Conn{return nil}

func (dao *daoEnt) SelectEnv(ctx context.Context,conn tx.Conn,ids []identity.ADT)(map[identity.ADT]termdec.DecRec,error){
	recs,err:=dao.GetRecs(ctx,conn,ids);if err!=nil{return nil,err}
	env:=make(map[identity.ADT]termdec.DecRec,len(recs));for _,rec:=range recs{env[rec.TermID]=rec};return env,nil
}
func (dao *daoEnt) GetRecs(ctx context.Context,conn tx.Conn,ids []identity.ADT)([]termdec.DecRec,error){
	recs:=make([]termdec.DecRec,0,len(ids))
	for _,id:=range ids{
		if id.IsEmpty(){return nil,identity.ErrEmpty}
		rows,err:=conn.Pgx.Query(ctx,selectByID,id.String());if err!=nil{return nil,err}
		dto,err:=pgx.CollectExactlyOneRow(rows,pgx.RowToStructByName[DecRec]);rows.Close();if err!=nil{return nil,err}
		sig,err:=selectTermSig(ctx,conn,dto.SigCK);if err!=nil{return nil,err}
		termID,err:=identity.ConvertFromString(dto.TermID);if err!=nil{return nil,err}
		descID,err:=identity.ConvertFromString(dto.DescID);if err!=nil{return nil,err}
		recs=append(recs,termdec.DecRec{TermID:termID,DescRef:descroot.RootRef{DescID:descID,DescRN:seqnum.ConvertFromInt(dto.DescRN)},Sig:sig})
	}
	return recs,nil
}
func (dao *daoEnt) GetQNByID(ctx context.Context,conn tx.Conn,id identity.ADT)(uniqsym.ADT,error){
	rows,err:=conn.Pgx.Query(ctx,`SELECT desc_qn FROM proc_desc_binds WHERE desc_id=$1`,id.String());if err!=nil{return uniqsym.ADT{},err};defer rows.Close()
	qn,err:=pgx.CollectExactlyOneRow(rows,pgx.RowTo[string]);if err!=nil{return uniqsym.ADT{},err};return uniqsym.ConvertFromString(qn)
}
func (dao *daoEnt) GetIDs(ctx context.Context,conn tx.Conn)([]identity.ADT,error){
	rows,err:=conn.Pgx.Query(ctx,`SELECT term_id FROM proc_term_decs`);if err!=nil{return nil,err};defer rows.Close()
	values,err:=pgx.CollectRows(rows,pgx.RowTo[string]);if err!=nil{return nil,err};ids:=make([]identity.ADT,len(values))
	for i,v:=range values{ids[i],err=identity.ConvertFromString(v);if err!=nil{return nil,err}};return ids,nil
}
const selectByID = `
SELECT d.term_id,d.desc_id,r.desc_rn,d.sig_ck
FROM proc_term_decs d JOIN proc_desc_roots r ON r.desc_id=d.desc_id
WHERE d.term_id=$1
`
func classifyPGError(err error,alreadyExists error)(bool,error){
	var pgErr *pgconn.PgError;if !errors.As(err,&pgErr){return false,err}
	if pgErr.Code=="23505"{return true,fmt.Errorf("%w: %s",alreadyExists,pgErr.ConstraintName)}
	return false,err
}
var _ termdec.Repo=(*daoEnt)(nil)
var _ = termvar.VarRec{}
