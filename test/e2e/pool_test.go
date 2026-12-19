package e2e

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	_ "github.com/jackc/pgx/v5/stdlib"

	"orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/test/fixture/pool"
	"orglang/go-engine/test/harness"
)

func TestPool(t *testing.T) {
	s := suite{}
	s.beforeAll(t)
	t.Run("WaitClose", s.waitClose)
	// t.Run("RecvSend", s.recvSend)
	// t.Run("CaseLab", s.caseLab)
	// t.Run("Call", s.call)
	// t.Run("Fwd", s.fwd)
}

type suite struct {
	api *ogen.Client
	db  *sql.DB
}

func (s *suite) beforeAll(t *testing.T) {
	db, err := sql.Open("pgx", "postgres://orglang:orglang@localhost:5432/orglang")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Logf("stop failed: %s", err)
		}
	})
	s.db = db
	s.api, err = ogen.NewClient("http://localhost:8080")
	if err != nil {
		t.Fatal(err)
	}
}

func (s *suite) beforeEach(t *testing.T) {
	tables := []string{
		"pool_desc_roots", "pool_desc_binds", "pool_desc_types", "pool_type_exprs", "pool_desc_terms", "pool_term_exprs", "pool_term_sigs",
		"pool_impl_binds", "pool_exec_roots", "pool_exec_evals", "pool_exec_vars", "pool_exec_comms", "pool_comm_acts",
		"proc_desc_roots", "proc_desc_binds", "proc_desc_types", "proc_type_exprs", "proc_desc_terms", "proc_term_exprs", "proc_term_sigs",
		"proc_impl_binds", "proc_exec_roots", "proc_exec_evals", "proc_exec_vars", "proc_exec_comms", "proc_comm_acts",
	}
	for _, table := range tables {
		if _, err := s.db.ExecContext(t.Context(), fmt.Sprintf("truncate table %v", table)); err != nil {
			t.Fatal(err)
		}
	}
}

func (s *suite) waitClose(t *testing.T) {
	s.beforeEach(t)
	closerQN, waiterQN := "closer-proc-qn", "waiter-proc-qn"
	descNS := "pool"
	typeName := "pool-type"
	typeQN := descNS + "." + typeName

	typeSpec := pool.NewTypeDefSpec(
		pool.WithTypeName(typeName),
		pool.WithTypeExpr(pool.NewTypeExpr(
			pool.WithExprKind("up"),
			pool.WithExprContExpr(pool.NewTypeExpr(
				pool.WithExprKind("with"),
				pool.WithExprProcQns(closerQN, waiterQN),
				pool.WithExprContExpr(pool.NewTypeExpr(
					pool.WithExprKind("down"),
					pool.WithExprContExpr(pool.NewTypeExpr(
						pool.WithExprKind("link"),
						pool.WithExprLink(pool.NewTypeLink(pool.WithTypeLinkQn(typeQN))),
					)),
				)),
			)),
		)),
	)
	genExpr, err := harness.NewPoolDescTypeExprSpec(typeSpec.Expr)
	if err != nil {
		t.Fatal(err)
	}
	genSpec := ogen.PoolTypeDefSpec{
		TypeName: ogen.AnySymbol(typeSpec.TypeName),
		TypeExpr: genExpr,
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := s.api.EditPoolDescription(t.Context(), &ogen.EditPoolDescReq{}, ogen.EditPoolDescriptionParams{
		Ns: ogen.AnyUniqsym(descNS),
		Rn: ogen.AnyRevnum(0),
	})
	if err != nil {
		t.Fatal(err)
	}
	gotDesc, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	if err != nil {
		t.Fatal(err)
	}
	if gotDesc.DescPtr.DescID == "" {
		t.Fatal("create pool description: empty desc_id")
	}
	wantDesc := pool.NewDescResp(pool.WithDescRespRef(pool.NewDescPtr(pool.WithDescRN(1))))
	if diff := cmp.Diff(wantDesc, gotDesc, gotDesc.CmpOptions()...); diff != "" {
		t.Fatalf("create pool description mismatch (-want +got):\n%s", diff)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	_, err = s.api.CreatePoolTypeDeclaration(
		t.Context(),
		&ogen.CreatePoolTypeDeclReq{TypeDecl: ogen.PoolTypeSigSpec{TypeName: ogen.AnySymbol(typeName), TypeVars: []ogen.AnyTypeVarSpec{}}},
		ogen.CreatePoolTypeDeclarationParams{DescId: ogen.AnyIdentity(gotDesc.DescPtr.DescID), Rn: ogen.AnyRevnum(gotDesc.DescPtr.DescRN)},
	)
	if err != nil {
		t.Fatal(err)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := s.api.CreatePoolTypeDefinition(
		t.Context(),
		&ogen.CreatePoolTypeDefReq{TypeDef: &genSpec},
		ogen.CreatePoolTypeDefinitionParams{DescId: ogen.AnyIdentity(gotDesc.DescPtr.DescID), Rn: ogen.AnyRevnum(gotDesc.DescPtr.DescRN + 1)},
	)
	if err != nil {
		t.Fatal(err)
	}
	gotTypeDef, err := harness.DecodeJSON[pool.TypeDefResp](createdTypeDef)
	if err != nil {
		t.Fatal(err)
	}
	if gotTypeDef.TypeID == "" || gotTypeDef.DescPtr.DescID == "" {
		t.Fatal("create pool type definition: empty generated identifier")
	}
	wantTypeDef := pool.NewTypeDefResp(pool.WithTypeDefRespRef(pool.NewDescPtr(pool.WithDescRN(3))))
	if diff := cmp.Diff(wantTypeDef, gotTypeDef, gotTypeDef.CmpOptions()...); diff != "" {
		t.Fatalf("create pool type definition mismatch (-want +got):\n%s", diff)
	}

	termName, execQN := "pool-term-qn", "pool-exec-qn"
	termQN := descNS + "." + termName
	assetPH, liabPH := "pool-asset-ph", "pool-liab-ph"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDecl, err := s.api.CreatePoolTermDeclaration(
		t.Context(),
		&ogen.CreatePoolTermDeclReq{
			TermName: ogen.AnySymbol(termName),
			LiabVar:  ogen.AnyTermVarSpec{CommPh: ogen.AnySymbol(liabPH), TypeQn: ogen.AnyUniqsym(typeName)},
			AssetVars: []ogen.AnyTermVarSpec{
				{CommPh: ogen.AnySymbol(assetPH), TypeQn: ogen.AnyUniqsym(typeName)},
			},
		},
		ogen.CreatePoolTermDeclarationParams{DescId: ogen.AnyIdentity(gotDesc.DescPtr.DescID), Rn: ogen.AnyRevnum(gotTypeDef.DescPtr.DescRN)},
	)
	if err != nil {
		t.Fatal(err)
	}
	gotDecl, err := harness.DecodeJSON[pool.TermDeclResp](createdDecl)
	if err != nil {
		t.Fatal(err)
	}
	if gotDecl.TermID == "" || gotDecl.DescPtr.DescID == "" {
		t.Fatal("create pool declaration: empty generated identifier")
	}
	wantDecl := pool.NewTermDeclResp(pool.WithTermDeclRespRef(pool.NewDescPtr(pool.WithDescRN(4))))
	if diff := cmp.Diff(wantDecl, gotDecl, gotDecl.CmpOptions()...); diff != "" {
		t.Fatalf("create pool declaration mismatch (-want +got):\n%s", diff)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdExec, err := s.api.CreatePoolExecution(t.Context(), &ogen.AnyEvalSpec{
		TermQn:  ogen.AnyUniqsym(termQN),
		LiabVar: ogen.AnyEvalVarSpec{CommPh: ogen.AnySymbol(liabPH), TermQn: ogen.AnyUniqsym(execQN)},
		AssetVars: []ogen.AnyEvalVarSpec{
			{CommPh: ogen.AnySymbol(assetPH), TermQn: ogen.AnyUniqsym(execQN)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	gotExec, err := harness.DecodeJSON[ogen.AnyExecEvalPtr](createdExec)
	if err != nil {
		t.Fatal(err)
	}
	if gotExec.EvalID == "" || gotExec.ExecPtr.ExecID == "" {
		t.Fatal("create pool execution: empty exec_id")
	}

	var termID string
	if err := s.db.QueryRowContext(t.Context(),
		"SELECT term_id FROM pool_exec_evals WHERE eval_id = $1", gotExec.EvalID,
	).Scan(&termID); err != nil {
		t.Fatalf("read Evaluation TermID: %v", err)
	}
	if termID != gotDecl.TermID {
		t.Fatalf("Evaluation TermID = %q, want %q", termID, gotDecl.TermID)
	}

	var providerEvalID, clientEvalID string
	if err := s.db.QueryRowContext(t.Context(),
		"SELECT provider_eval_id, client_eval_id FROM pool_exec_comms WHERE provider_exec_id = $1 AND client_exec_id = $1",
		gotExec.ExecPtr.ExecID,
	).Scan(&providerEvalID, &clientEvalID); err != nil {
		t.Fatalf("read Communication Evaluation pointers: %v", err)
	}
	if providerEvalID != gotExec.EvalID || clientEvalID != gotExec.EvalID {
		t.Fatalf("Communication Evaluation pointers = (%q, %q), want (%q, %q)",
			providerEvalID, clientEvalID, gotExec.EvalID, gotExec.EvalID)
	}

	var releaseSum ogen.PoolExecTermExprSpecSum
	releaseSum.SetPoolExecTermReleaseSpec(ogen.PoolExecTermReleaseSpec{CommPh: ogen.AnySymbol(assetPH)})
	var releaseExpr ogen.PoolExecTermExprSpec
	releaseExpr.SetOneOf(releaseSum)

	var hireSum ogen.PoolExecTermExprSpecSum
	hireSum.SetPoolExecTermHireSpec(ogen.PoolExecTermHireSpec{
		CommPh:   ogen.AnySymbol(assetPH),
		ProcQn:   ogen.AnyUniqsym(closerQN),
		ContExpr: &releaseExpr,
	})
	var hireExpr ogen.PoolExecTermExprSpec
	hireExpr.SetOneOf(hireSum)

	var acquireSum ogen.PoolExecTermExprSpecSum
	acquireSum.SetPoolExecTermAcquireSpec(ogen.PoolExecTermAcquireSpec{
		CommPh:   ogen.AnySymbol(assetPH),
		ContExpr: &hireExpr,
	})
	var acquireExpr ogen.PoolExecTermExprSpec
	acquireExpr.SetOneOf(acquireSum)

	err = s.api.StepPoolExecution(t.Context(), &ogen.PoolExecStepSpec{
		EvalPtr:  ogen.AnyExecEvalPtr{EvalID: gotExec.EvalID, ExecPtr: ogen.AnyExecRootPtr{ExecID: gotExec.ExecPtr.ExecID, ExecRn: gotExec.ExecPtr.ExecRn}},
		PoolExpr: &acquireExpr,
	})
	if err != nil {
		t.Fatal(err)
	}

	// The first step advances the Execution root. Refresh its authoritative
	// revision before submitting the next step instead of reusing the stale
	// pointer returned by creation.
	evalPtrs, err := s.api.ListPoolExecutions(t.Context(), ogen.ListPoolExecutionsParams{
		ID: ogen.AnyIdentity(gotDecl.TermID),
	})
	if err != nil {
		t.Fatal(err)
	}
	var currentEvalPtr *ogen.AnyExecEvalPtr
	for i := range evalPtrs {
		if evalPtrs[i].EvalID == gotExec.EvalID {
			currentEvalPtr = &evalPtrs[i]
			break
		}
	}
	if currentEvalPtr == nil {
		t.Fatalf("list pool executions: execution %q not found", gotExec.EvalID)
	}
	if currentEvalPtr.ExecPtr.ExecID != gotExec.ExecPtr.ExecID {
		t.Fatalf("list pool executions: execution identity changed from %q to %q", gotExec.ExecPtr.ExecID, currentEvalPtr.ExecPtr.ExecID)
	}
	if currentEvalPtr.ExecPtr.ExecRn <= gotExec.ExecPtr.ExecRn {
		t.Fatalf("list pool executions: revision = %d, want greater than initial revision %d", currentEvalPtr.ExecPtr.ExecRn, gotExec.ExecPtr.ExecRn)
	}

	var detachSum ogen.PoolExecTermExprSpecSum
	detachSum.SetPoolExecTermDetachSpec(ogen.PoolExecTermDetachSpec{CommPh: ogen.AnySymbol(liabPH)})
	var detachExpr ogen.PoolExecTermExprSpec
	detachExpr.SetOneOf(detachSum)

	var applySum ogen.PoolExecTermExprSpecSum
	applySum.SetPoolExecTermApplySpec(ogen.PoolExecTermApplySpec{
		CommPh:   ogen.AnySymbol(liabPH),
		ProcQn:   ogen.AnyUniqsym(closerQN),
		ContExpr: &detachExpr,
	})
	var applyExpr ogen.PoolExecTermExprSpec
	applyExpr.SetOneOf(applySum)

	var acceptSum ogen.PoolExecTermExprSpecSum
	acceptSum.SetPoolExecTermAcceptSpec(ogen.PoolExecTermAcceptSpec{
		CommPh:   ogen.AnySymbol(liabPH),
		ContExpr: &applyExpr,
	})
	var acceptExpr ogen.PoolExecTermExprSpec
	acceptExpr.SetOneOf(acceptSum)

	err = s.api.StepPoolExecution(t.Context(), &ogen.PoolExecStepSpec{
		EvalPtr:  *currentEvalPtr,
		PoolExpr: &acceptExpr,
	})
	if err != nil {
		t.Fatal(err)
	}
}
