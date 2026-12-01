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

func poolTypeExprSpec(expr pool.TypeExpr) (harness.PoolTypeExprSpec, error) {
	var result harness.PoolTypeExprSpec

	switch expr.Kind {
	case "one":
		if err := result.FromPoolTypeOneSpec(harness.PoolTypeOneSpec{}); err != nil {
			return result, err
		}
	case "link":
		if expr.Link == nil {
			return result, fmt.Errorf("pool type expression %q requires a link", expr.Kind)
		}
		if err := result.FromPoolTypeLinkSpec(harness.PoolTypeLinkSpec{
			Link: harness.AnyTypeLinkSpec{TypeQn: expr.Link.TypeQn},
		}); err != nil {
			return result, err
		}
	case "up", "down":
		if expr.ContExpr == nil {
			return result, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		contExpr, err := poolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return result, err
		}
		if expr.Kind == "up" {
			err = result.FromPoolTypeUpSpec(harness.PoolTypeUpSpec{ContExpr: contExpr})
		} else {
			err = result.FromPoolTypeDownSpec(harness.PoolTypeDownSpec{ContExpr: contExpr})
		}
		if err != nil {
			return result, err
		}
	case "with", "plus":
		if expr.ContExpr == nil {
			return result, fmt.Errorf("pool type expression %q requires cont_expr", expr.Kind)
		}
		contExpr, err := poolTypeExprSpec(*expr.ContExpr)
		if err != nil {
			return result, err
		}
		if expr.Kind == "with" {
			err = result.FromPoolTypeWithSpec(harness.PoolTypeWithSpec{
				ProcQns:  expr.ProcQns,
				ContExpr: contExpr,
			})
		} else {
			err = result.FromPoolTypePlusSpec(harness.PoolTypePlusSpec{
				ProcQns:  expr.ProcQns,
				ContExpr: contExpr,
			})
		}
		if err != nil {
			return result, err
		}
	default:
		return result, fmt.Errorf("unknown pool type expression kind %q", expr.Kind)
	}

	return result, nil
}

func (s *suite) waitClose(t *testing.T) {
	s.beforeEach(t)
	closerProcQN, waiterProcQN := "closer-proc-qn", "waiter-proc-qn"
	descNS := "pool"
	typeName := "pool-type"
	poolTypeQN := descNS + "." + typeName

	fixtureTypeSpec := pool.NewTypeDefSpec(
		pool.WithTypeName(typeName),
		pool.WithTypeExpr(pool.TypeExpr{
			Kind: "up",
			ContExpr: &pool.TypeExpr{
				Kind:    "with",
				ProcQns: []string{closerProcQN, waiterProcQN},
				ContExpr: &pool.TypeExpr{
					Kind: "down",
					ContExpr: &pool.TypeExpr{
						Kind: "link",
						Link: &pool.TypeLink{TypeQn: poolTypeQN},
					},
				},
			},
		}),
	)
	typeExpr, err := poolTypeExprSpec(fixtureTypeSpec.Expr)
	if err != nil {
		t.Fatal(err)
	}
	typeSpec := harness.PoolTypeDefSpec{
		TypeName: fixtureTypeSpec.TypeName,
		Expr:     typeExpr,
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDescription, err := s.api.CreatePoolDescription(t.Context(), harness.CreatePoolDescriptionJSONRequestBody{DescNs: descNS})
	if err != nil {
		t.Fatal(err)
	}
	if createdDescription.StatusCode != http.StatusCreated {
		t.Fatalf("create pool description: status %d", createdDescription.StatusCode)
	}
	description, err := harness.DecodeJSON[pool.DescResp](createdDescription)
	if err != nil {
		t.Fatal(err)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdType, err := s.api.CreatePoolTypeDefinition(
		t.Context(),
		description.DescRef.DescID,
		&harness.CreatePoolTypeDefinitionParams{Rn: description.DescRef.DescRN},
		harness.CreatePoolTypeDefinitionJSONRequestBody{Spec: typeSpec},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdType.StatusCode != http.StatusCreated {
		t.Fatalf("create pool type definition: status %d", createdType.StatusCode)
	}
	typeDefinition, err := harness.DecodeJSON[pool.TypeDefResp](createdType)
	if err != nil {
		t.Fatal(err)
	}

	poolTermName, poolExecQN := "pool-term-qn", "pool-exec-qn"
	poolTermQN := descNS + "." + poolTermName
	poolAssetPH, poolLiabPH := "pool-asset-ph", "pool-liab-ph"
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDeclaration, err := s.api.CreatePoolTermDeclaration(
		t.Context(),
		description.DescRef.DescID,
		&harness.CreatePoolTermDeclarationParams{Rn: typeDefinition.DescRef.DescRN},
		harness.CreatePoolTermDeclarationJSONRequestBody{
			TermName: poolTermName,
			LiabVar:  harness.AnyTermVarSpec{CommPh: poolLiabPH, TypeQn: poolTypeQN},
			AssetVars: []harness.AnyTermVarSpec{
				{CommPh: poolAssetPH, TypeQn: poolTypeQN},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdDeclaration.StatusCode != http.StatusCreated {
		t.Fatalf("create pool declaration: status %d", createdDeclaration.StatusCode)
	}
	if _, err := harness.DecodeJSON[pool.TermDeclResp](createdDeclaration); err != nil {
		t.Fatal(err)
	}

	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdExecution, err := s.api.CreatePoolExecution(t.Context(), harness.CreatePoolExecutionJSONRequestBody{
		TermQn:  poolTermQN,
		LiabVar: harness.AnyEvalVarSpec{CommPh: poolLiabPH, TermQn: poolExecQN},
		AssetVars: []harness.AnyEvalVarSpec{
			{CommPh: poolAssetPH, TermQn: poolExecQN},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if createdExecution.StatusCode != http.StatusCreated {
		t.Fatalf("create pool execution: status %d", createdExecution.StatusCode)
	}
	poolExecRef, err := harness.DecodeJSON[pool.ExecRootRef](createdExecution)
	if err != nil {
		t.Fatal(err)
	}

	stepped, err := s.api.StepPoolExecution(t.Context(), harness.StepPoolExecutionJSONRequestBody{
		RootRef: harness.AnyExecRootRef{ExecId: poolExecRef.ExecID, ExecRn: poolExecRef.ExecRN},
		PoolExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
			return expr.FromPoolTermAcquireSpec(harness.PoolTermAcquireSpec{
				CommPh: poolAssetPH,
				ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
					return expr.FromPoolTermHireSpec(harness.PoolTermHireSpec{
						CommPh:   poolAssetPH,
						ProcQn:   closerProcQN,
						ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
							return expr.FromPoolTermReleaseSpec(harness.PoolTermReleaseSpec{CommPh: poolAssetPH})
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
		if err := stepped.Body.Close(); err != nil {
			t.Errorf("close step response body: %v", err)
		}
	}()
	if stepped.StatusCode >= http.StatusBadRequest {
		t.Fatalf("step pool execution: status %d", stepped.StatusCode)
	}

	stepped, err = s.api.StepPoolExecution(t.Context(), harness.StepPoolExecutionJSONRequestBody{
		RootRef: harness.AnyExecRootRef{ExecId: poolExecRef.ExecID, ExecRn: poolExecRef.ExecRN},
		PoolExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
			return expr.FromPoolTermAcceptSpec(harness.PoolTermAcceptSpec{
				CommPh: poolLiabPH,
				ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
					return expr.FromPoolTermApplySpec(harness.PoolTermApplySpec{
						CommPh:   poolLiabPH,
						ProcQn:   closerProcQN,
						ContExpr: poolTermExpr(t, func(expr *harness.PoolTermExprSpec) error {
							return expr.FromPoolTermDetachSpec(harness.PoolTermDetachSpec{CommPh: poolLiabPH})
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
		if err := stepped.Body.Close(); err != nil {
			t.Errorf("close step response body: %v", err)
		}
	}()
	if stepped.StatusCode >= http.StatusBadRequest {
		t.Fatalf("step pool execution: status %d", stepped.StatusCode)
	}
}
