package e2e

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	api "orglang/go-engine/test"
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
	api *api.ClientWithResponses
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
	s.api, err = api.NewClientWithResponses("http://localhost:8080")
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

// The generated OpenAPI union types intentionally hide their discriminator
// storage. Decode a contract-shaped value to construct them from JSON.
func poolTypeExpr(kind string, value any) api.PoolTypeExprSpec {
	return decodeUnion[api.PoolTypeExprSpec](kind, value)
}

func poolTermExpr(kind string, value any) api.PoolTermExprSpec {
	return decodeUnion[api.PoolTermExprSpec](kind, value)
}

func decodeUnion[T any](kind string, value any) T {
	var result T
	payload, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(payload, &fields); err != nil {
		panic(err)
	}
	fields["kind"], _ = json.Marshal(kind)
	payload, err = json.Marshal(fields)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		panic(err)
	}
	return result
}

func (s *suite) waitClose(t *testing.T) {
	s.beforeEach(t)
	closerProcQN, waiterProcQN := "closer-proc-qn", "waiter-proc-qn"
	descNS := "pool"
	typeName := "pool-type"
	poolTypeQN := descNS + "." + typeName

	typeSpec := api.PoolTypeDefSpec{
		TypeName: typeName,
		Expr: poolTypeExpr("up", api.PoolTypeUpSpec{
			ContExpr: poolTypeExpr("with", api.PoolTypeWithSpec{
				ProcQns: []string{closerProcQN, waiterProcQN},
				ContExpr: poolTypeExpr("down", api.PoolTypeDownSpec{
					ContExpr: poolTypeExpr("link", api.PoolTypeLinkSpec{
						Link: api.AnyTypeLinkSpec{TypeQn: poolTypeQN},
					}),
				}),
			}),
		}),
	}
	createdDescription, err := s.api.CreatePoolDescriptionWithResponse(t.Context(), api.CreatePoolDescriptionJSONRequestBody{DescNs: descNS})
	if err != nil {
		t.Fatal(err)
	}
	if createdDescription.StatusCode() != http.StatusCreated || createdDescription.JSON201 == nil {
		t.Fatalf("create pool description: status %d: %s", createdDescription.StatusCode(), createdDescription.GetBody())
	}

	createdType, err := s.api.CreatePoolTypeDefinitionWithResponse(
		t.Context(),
		createdDescription.JSON201.DescRef.DescId,
		&api.CreatePoolTypeDefinitionParams{Rn: createdDescription.JSON201.DescRef.DescRn},
		api.CreatePoolTypeDefinitionJSONRequestBody{Spec: typeSpec},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdType.StatusCode() != http.StatusCreated || createdType.JSON201 == nil {
		t.Fatalf("create pool type definition: status %d: %s", createdType.StatusCode(), createdType.GetBody())
	}

	poolTermName, poolExecQN := "pool-term-qn", "pool-exec-qn"
	poolTermQN := descNS + "." + poolTermName
	poolAssetPH, poolLiabPH := "pool-asset-ph", "pool-liab-ph"
	createdDeclaration, err := s.api.CreatePoolTermDeclarationWithResponse(
		t.Context(),
		createdDescription.JSON201.DescRef.DescId,
		&api.CreatePoolTermDeclarationParams{Rn: createdType.JSON201.DescRef.DescRn},
		api.CreatePoolTermDeclarationJSONRequestBody{
			TermName: poolTermName,
			LiabVar:  api.AnyTermVarSpec{CommPh: poolLiabPH, TypeQn: poolTypeQN},
			AssetVars: []api.AnyTermVarSpec{
				{CommPh: poolAssetPH, TypeQn: poolTypeQN},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if createdDeclaration.StatusCode() != http.StatusCreated || createdDeclaration.JSON201 == nil {
		t.Fatalf("create pool declaration: status %d: %s", createdDeclaration.StatusCode(), createdDeclaration.GetBody())
	}

	createdExecution, err := s.api.CreatePoolExecutionWithResponse(t.Context(), api.CreatePoolExecutionJSONRequestBody{
		TermQn:  poolTermQN,
		LiabVar: api.AnyEvalVarSpec{CommPh: poolLiabPH, TermQn: poolExecQN},
		AssetVars: []api.AnyEvalVarSpec{
			{CommPh: poolAssetPH, TermQn: poolExecQN},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if createdExecution.StatusCode() != http.StatusCreated || createdExecution.JSON201 == nil {
		t.Fatalf("create pool execution: status %d: %s", createdExecution.StatusCode(), createdExecution.GetBody())
	}
	poolExecRef := *createdExecution.JSON201

	stepped, err := s.api.StepPoolExecutionWithResponse(t.Context(), api.StepPoolExecutionJSONRequestBody{
		RootRef: poolExecRef,
		PoolExpr: poolTermExpr("acquire", api.PoolTermAcquireSpec{
			CommPh: poolAssetPH,
			ContExpr: poolTermExpr("hire", api.PoolTermHireSpec{
				CommPh:   poolAssetPH,
				ProcQn:   closerProcQN,
				ContExpr: poolTermExpr("release", api.PoolTermReleaseSpec{CommPh: poolAssetPH}),
			}),
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if stepped.StatusCode() >= http.StatusBadRequest {
		t.Fatalf("step pool execution: status %d: %s", stepped.StatusCode(), stepped.GetBody())
	}

	stepped, err = s.api.StepPoolExecutionWithResponse(t.Context(), api.StepPoolExecutionJSONRequestBody{
		RootRef: poolExecRef,
		PoolExpr: poolTermExpr("accept", api.PoolTermAcceptSpec{
			CommPh: poolLiabPH,
			ContExpr: poolTermExpr("apply", api.PoolTermApplySpec{
				CommPh:   poolLiabPH,
				ProcQn:   closerProcQN,
				ContExpr: poolTermExpr("detach", api.PoolTermDetachSpec{CommPh: poolLiabPH}),
			}),
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if stepped.StatusCode() >= http.StatusBadRequest {
		t.Fatalf("step pool execution: status %d: %s", stepped.StatusCode(), stepped.GetBody())
	}
}
