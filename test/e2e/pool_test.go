package e2e

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	_ "github.com/jackc/pgx/v5/stdlib"

	"orglang/go-engine/test/fixture/pool"
	"orglang/go-engine/internal/app/web/api/ogen"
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
	api *harness.Client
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
	s.api, err = harness.NewAPIClient("http://localhost:8080", nil)
	if err != nil {
		t.Fatal(err)
	}
}

func (s *suite) beforeEach(t *testing.T) {
	tables := []string{
		"pool_desc_roots", "pool_desc_binds", "pool_desc_types", "pool_type_exprs", "pool_desc_terms", "pool_term_exprs", "pool_term_sigs",
		"pool_impl_binds", "pool_exec_evals", "pool_exec_vars", "pool_exec_comms", "pool_comm_acts",
		"proc_desc_roots", "proc_desc_binds", "proc_desc_types", "proc_type_exprs", "proc_desc_terms", "proc_term_exprs", "proc_term_sigs",
		"proc_impl_binds", "proc_exec_evals", "proc_exec_vars", "proc_exec_comms", "proc_comm_acts",
	}
	for _, table := range tables {
		if _, err := s.db.ExecContext(t.Context(), fmt.Sprintf("truncate table %v", table)); err != nil {
			t.Fatal(err)
		}
	}
}

func poolTermExpr(t *testing.T, setVariant func(*ogen.PoolTermExprSpec) error) *ogen.PoolTermExprSpec {
	t.Helper()

	var expr ogen.PoolTermExprSpec
	if err := setVariant(&expr); err != nil {
		t.Fatal(err)
	}
	return &expr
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
	genExpr, err := harness.NewPoolTypeExprSpec(typeSpec.Expr)
	if err != nil {
		t.Fatal(err)
	}
	genSpec := ogen.PoolTypeDefSpec{
		TypeName: ogen.AnySymbol(typeSpec.TypeName),
		Expr:     &genExpr,
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := s.api.CreatePoolDescription(t.Context(), ogen.PoolCreateDescriptionRequest{DescNs: ogen.AnyUniqsym(descNS)})
	if err != nil {
		t.Fatal(err)
	}
	if createdDesc.StatusCode != http.StatusCreated {
		t.Fatalf("create pool description: status %d", createdDesc.StatusCode)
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
	createdTypeDecl, err := s.api.CreatePoolTypeDeclaration(
		t.Context(),
		ogen.CreatePoolTypeDeclarationParams{DescId: ogen.AnyIdentity(gotDesc.DescPtr.DescID), Rn: ogen.AnyRevnum(gotDesc.DescPtr.DescRN)},
		ogen.PoolCreateTypeDeclarationRequest{Spec: ogen.PoolTypeSigSpec{TypeName: ogen.AnySymbol(typeName), Vars: []ogen.AnyTypeVarSpec{}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdTypeDecl.StatusCode != http.StatusCreated {
		t.Fatalf("create pool type declaration: status %d", createdTypeDecl.StatusCode)
	}
	if err := createdTypeDecl.Body.Close(); err != nil {
		t.Errorf("close type declaration response body: %v", err)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := s.api.CreatePoolTypeDefinition(
		t.Context(),
		ogen.CreatePoolTypeDefinitionParams{DescId: ogen.AnyIdentity(gotDesc.DescPtr.DescID), Rn: ogen.AnyRevnum(gotDesc.DescPtr.DescRN + 1)},
		ogen.PoolCreateTypeDefinitionRequest{Spec: &genSpec},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdTypeDef.StatusCode != http.StatusCreated {
		t.Fatalf("create pool type definition: status %d", createdTypeDef.StatusCode)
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
		ogen.CreatePoolTermDeclarationParams{DescId: ogen.AnyIdentity(gotDesc.DescPtr.DescID), Rn: ogen.AnyRevnum(gotTypeDef.DescPtr.DescRN)},
		ogen.PoolCreateTermDeclarationRequest{
			TermName: ogen.AnySymbol(termName),
			LiabVar:  ogen.AnyTermVarSpec{CommPh: ogen.AnySymbol(liabPH), TypeQn: ogen.AnyUniqsym(typeName)},
			AssetVars: []ogen.AnyTermVarSpec{
				{CommPh: ogen.AnySymbol(assetPH), TypeQn: ogen.AnyUniqsym(typeName)},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdDecl.StatusCode != http.StatusCreated {
		t.Fatalf("create pool declaration: status %d", createdDecl.StatusCode)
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
	createdExec, err := s.api.CreatePoolExecution(t.Context(), ogen.AnyEvalSpec{
		TermQn:  ogen.AnyUniqsym(termQN),
		LiabVar: ogen.AnyEvalVarSpec{CommPh: ogen.AnySymbol(liabPH), TermQn: ogen.AnyUniqsym(execQN)},
		AssetVars: []ogen.AnyEvalVarSpec{
			{CommPh: ogen.AnySymbol(assetPH), TermQn: ogen.AnyUniqsym(execQN)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if createdExec.StatusCode != http.StatusCreated {
		t.Fatalf("create pool execution: status %d", createdExec.StatusCode)
	}
	gotExec, err := harness.DecodeJSON[pool.ExecRootRef](createdExec)
	if err != nil {
		t.Fatal(err)
	}
	if gotExec.ExecID == "" {
		t.Fatal("create pool execution: empty exec_id")
	}
	wantExec := pool.NewExecRootRef()
	if diff := cmp.Diff(wantExec, gotExec, gotExec.CmpOptions()...); diff != "" {
		t.Fatalf("create pool execution mismatch (-want +got):\n%s", diff)
	}

	stepResp, err := s.api.StepPoolExecution(t.Context(), ogen.PoolStepSpec{
		RootRef: ogen.AnyExecRootRef{ExecID: ogen.AnyIdentity(gotExec.ExecID), ExecRn: ogen.AnyRevnum(gotExec.ExecRN)},
		PoolExpr: poolTermExpr(t, func(expr *ogen.PoolTermExprSpec) error {
			return harness.SetPoolTermAcquireSpec(expr, ogen.PoolTermAcquireSpec{
				CommPh: ogen.AnySymbol(assetPH),
				ContExpr: poolTermExpr(t, func(expr *ogen.PoolTermExprSpec) error {
					return harness.SetPoolTermHireSpec(expr, ogen.PoolTermHireSpec{
						CommPh: ogen.AnySymbol(assetPH),
						ProcQn: ogen.AnyUniqsym(closerQN),
						ContExpr: poolTermExpr(t, func(expr *ogen.PoolTermExprSpec) error {
							return harness.SetPoolTermReleaseSpec(expr, ogen.PoolTermReleaseSpec{CommPh: ogen.AnySymbol(assetPH)})
						}),
					})
				}),
			})
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stepResp.Body.Close(); err != nil {
			t.Errorf("close step response body: %v", err)
		}
	}()
	if stepResp.StatusCode >= http.StatusBadRequest {
		t.Fatalf("step pool execution: status %d", stepResp.StatusCode)
	}

	stepResp, err = s.api.StepPoolExecution(t.Context(), ogen.PoolStepSpec{
		RootRef: ogen.AnyExecRootRef{ExecID: ogen.AnyIdentity(gotExec.ExecID), ExecRn: ogen.AnyRevnum(gotExec.ExecRN)},
		PoolExpr: poolTermExpr(t, func(expr *ogen.PoolTermExprSpec) error {
			return harness.SetPoolTermAcceptSpec(expr, ogen.PoolTermAcceptSpec{
				CommPh: ogen.AnySymbol(liabPH),
				ContExpr: poolTermExpr(t, func(expr *ogen.PoolTermExprSpec) error {
					return harness.SetPoolTermApplySpec(expr, ogen.PoolTermApplySpec{
						CommPh: ogen.AnySymbol(liabPH),
						ProcQn: ogen.AnyUniqsym(closerQN),
						ContExpr: poolTermExpr(t, func(expr *ogen.PoolTermExprSpec) error {
							return harness.SetPoolTermDetachSpec(expr, ogen.PoolTermDetachSpec{CommPh: ogen.AnySymbol(liabPH)})
						}),
					})
				}),
			})
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stepResp.Body.Close(); err != nil {
			t.Errorf("close step response body: %v", err)
		}
	}()
	if stepResp.StatusCode >= http.StatusBadRequest {
		t.Fatalf("step pool execution: status %d", stepResp.StatusCode)
	}
}
