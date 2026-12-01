package e2e

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"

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
		"pool_desc_roots", "pool_desc_binds", "pool_type_defs", "pool_type_exprs", "pool_desc_terms", "pool_term_exprs",
		"pool_impl_binds", "pool_exec_evals", "pool_exec_vars", "pool_exec_comms", "pool_comm_acts",
		"proc_desc_roots", "proc_desc_binds", "proc_type_defs", "proc_type_exprs", "proc_desc_terms", "proc_term_exprs",
		"proc_impl_binds", "proc_exec_evals", "proc_exec_vars", "proc_exec_comms", "proc_comm_acts",
	}
	for _, table := range tables {
		if _, err := s.db.ExecContext(t.Context(), fmt.Sprintf("truncate table %v", table)); err != nil {
			t.Fatal(err)
		}
	}
}

func poolTermExpr(t *testing.T, setVariant func(*harness.PoolTermExprSpec) error) harness.PoolTermExprSpec {
	t.Helper()

	var expr harness.PoolTermExprSpec
	if err := setVariant(&expr); err != nil {
		t.Fatal(err)
	}
	return expr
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
		TypeName: typeSpec.TypeName,
		Expr:     genExpr,
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDesc, err := s.api.CreatePoolDescription(t.Context(), harness.CreatePoolDescriptionJSONRequestBody{DescNs: descNS})
	if err != nil {
		t.Fatal(err)
	}
	if createdDesc.StatusCode != http.StatusCreated {
		t.Fatalf("create pool description: status %d", createdDesc.StatusCode)
	}
	desc, err := harness.DecodeJSON[pool.DescResp](createdDesc)
	if err != nil {
		t.Fatal(err)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdTypeDef, err := s.api.CreatePoolTypeDefinition(
		t.Context(),
		desc.DescRef.DescID,
		&harness.CreatePoolTypeDefinitionParams{Rn: desc.DescRef.DescRN},
		harness.CreatePoolTypeDefinitionJSONRequestBody{Spec: genSpec},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdTypeDef.StatusCode != http.StatusCreated {
		t.Fatalf("create pool type definition: status %d", createdTypeDef.StatusCode)
	}
	typeDef, err := harness.DecodeJSON[pool.TypeDefResp](createdTypeDef)
	if err != nil {
		t.Fatal(err)
	}

	termName, execQN := "pool-term-qn", "pool-exec-qn"
	termQN := descNS + "." + termName
	assetPH, liabPH := "pool-asset-ph", "pool-liab-ph"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDecl, err := s.api.CreatePoolTermDeclaration(
		t.Context(),
		desc.DescRef.DescID,
		&harness.CreatePoolTermDeclarationParams{Rn: typeDef.DescRef.DescRN},
		harness.CreatePoolTermDeclarationJSONRequestBody{
			TermName: termName,
			LiabVar:  harness.AnyTermVarSpec{CommPh: liabPH, TypeQn: typeQN},
			AssetVars: []harness.AnyTermVarSpec{
				{CommPh: assetPH, TypeQn: typeQN},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdDecl.StatusCode != http.StatusCreated {
		t.Fatalf("create pool declaration: status %d", createdDecl.StatusCode)
	}
	if _, err := harness.DecodeJSON[pool.TermDeclResp](createdDecl); err != nil {
		t.Fatal(err)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdExec, err := s.api.CreatePoolExecution(t.Context(), harness.CreatePoolExecutionJSONRequestBody{
		TermQn:  termQN,
		LiabVar: harness.AnyEvalVarSpec{CommPh: liabPH, TermQn: execQN},
		AssetVars: []harness.AnyEvalVarSpec{
			{CommPh: assetPH, TermQn: execQN},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if createdExec.StatusCode != http.StatusCreated {
		t.Fatalf("create pool execution: status %d", createdExec.StatusCode)
	}
	execRef, err := harness.DecodeJSON[pool.ExecRootRef](createdExec)
	if err != nil {
		t.Fatal(err)
	}

	stepResp, err := s.api.StepPoolExecution(t.Context(), harness.StepPoolExecutionJSONRequestBody{
		RootRef: harness.AnyExecRootRef{ExecId: execRef.ExecID, ExecRn: execRef.ExecRN},
		PoolExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
			return expr.FromPoolTermAcquireSpec(harness.PoolTermAcquireSpec{
				CommPh: assetPH,
				ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
					return expr.FromPoolTermHireSpec(harness.PoolTermHireSpec{
						CommPh: assetPH,
						ProcQn: closerQN,
						ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
							return expr.FromPoolTermReleaseSpec(harness.PoolTermReleaseSpec{CommPh: assetPH})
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
		RootRef: harness.AnyExecRootRef{ExecId: execRef.ExecID, ExecRn: execRef.ExecRN},
		PoolExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
			return expr.FromPoolTermAcceptSpec(harness.PoolTermAcceptSpec{
				CommPh: liabPH,
				ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
					return expr.FromPoolTermApplySpec(harness.PoolTermApplySpec{
						CommPh: liabPH,
						ProcQn: closerQN,
						ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
							return expr.FromPoolTermDetachSpec(harness.PoolTermDetachSpec{CommPh: liabPH})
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
