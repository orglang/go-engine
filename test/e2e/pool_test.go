package e2e

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	_ "github.com/jackc/pgx/v5/stdlib"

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

func poolTermExpr(t *testing.T, setVariant func(*harness.PoolTermExprSpec) error) *harness.PoolTermExprSpec {
	t.Helper()

	var expr harness.PoolTermExprSpec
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
	genSpec := harness.PoolTypeDefSpec{
		TypeName: harness.AnySymbol(typeSpec.TypeName),
		Expr:     &genExpr,
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := s.api.CreatePoolDescription(t.Context(), harness.CreatePoolDescriptionJSONRequestBody{DescNs: harness.AnyUniqsym(descNS)})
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
		gotDesc.DescPtr.DescID,
		&harness.CreatePoolTypeDeclarationParams{Rn: gotDesc.DescPtr.DescRN},
		harness.CreatePoolTypeDeclarationJSONRequestBody{Spec: harness.PoolTypeSigSpec{TypeName: harness.AnySymbol(typeName), Vars: []harness.AnyTypeVarSpec{}}},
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
		gotDesc.DescPtr.DescID,
		&harness.CreatePoolTypeDefinitionParams{Rn: gotDesc.DescPtr.DescRN + 1},
		harness.CreatePoolTypeDefinitionJSONRequestBody{Spec: &genSpec},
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
		gotDesc.DescPtr.DescID,
		&harness.CreatePoolTermDeclarationParams{Rn: gotTypeDef.DescPtr.DescRN},
		harness.CreatePoolTermDeclarationJSONRequestBody{
			TermName: harness.AnySymbol(termName),
			LiabVar:  harness.AnyTermVarSpec{CommPh: harness.AnySymbol(liabPH), TypeQn: harness.AnyUniqsym(typeName)},
			AssetVars: []harness.AnyTermVarSpec{
				{CommPh: harness.AnySymbol(assetPH), TypeQn: harness.AnyUniqsym(typeName)},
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
	createdExec, err := s.api.CreatePoolExecution(t.Context(), harness.CreatePoolExecutionJSONRequestBody{
		TermQn:  harness.AnyUniqsym(termQN),
		LiabVar: harness.AnyEvalVarSpec{CommPh: harness.AnySymbol(liabPH), TermQn: harness.AnyUniqsym(execQN)},
		AssetVars: []harness.AnyEvalVarSpec{
			{CommPh: harness.AnySymbol(assetPH), TermQn: harness.AnyUniqsym(execQN)},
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

	stepResp, err := s.api.StepPoolExecution(t.Context(), harness.StepPoolExecutionJSONRequestBody{
		RootRef: harness.AnyExecRootRef{ExecID: harness.AnyIdentity(gotExec.ExecID), ExecRn: harness.AnyRevnum(gotExec.ExecRN)},
		PoolExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
			return harness.SetPoolTermAcquireSpec(expr, harness.PoolTermAcquireSpec{
				CommPh: harness.AnySymbol(assetPH),
				ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
					return harness.SetPoolTermHireSpec(expr, harness.PoolTermHireSpec{
						CommPh: harness.AnySymbol(assetPH),
						ProcQn: harness.AnyUniqsym(closerQN),
						ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
							return harness.SetPoolTermReleaseSpec(expr, harness.PoolTermReleaseSpec{CommPh: harness.AnySymbol(assetPH)})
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

	stepResp, err = s.api.StepPoolExecution(t.Context(), harness.StepPoolExecutionJSONRequestBody{
		RootRef: harness.AnyExecRootRef{ExecID: harness.AnyIdentity(gotExec.ExecID), ExecRn: harness.AnyRevnum(gotExec.ExecRN)},
		PoolExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
			return harness.SetPoolTermAcceptSpec(expr, harness.PoolTermAcceptSpec{
				CommPh: harness.AnySymbol(liabPH),
				ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
					return harness.SetPoolTermApplySpec(expr, harness.PoolTermApplySpec{
						CommPh: harness.AnySymbol(liabPH),
						ProcQn: harness.AnyUniqsym(closerQN),
						ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
							return harness.SetPoolTermDetachSpec(expr, harness.PoolTermDetachSpec{CommPh: harness.AnySymbol(liabPH)})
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
