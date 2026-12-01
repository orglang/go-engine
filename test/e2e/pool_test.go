package e2e

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"

	poolfixture "orglang/go-engine/test/fixture/pool"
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

func poolTermExpr(kind string, value any) harness.PoolTermExprSpec {
	return decodeUnion[harness.PoolTermExprSpec](kind, value)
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

	fixtureTypeSpec := poolfixture.NewTypeDefinitionSpecWith(
		poolfixture.WithTypeName(typeName),
		poolfixture.WithTypeExpr(poolfixture.TypeExpr{
			Kind: "up",
			ContExpr: &poolfixture.TypeExpr{
				Kind:    "with",
				ProcQns: []string{closerProcQN, waiterProcQN},
				ContExpr: &poolfixture.TypeExpr{
					Kind: "down",
					ContExpr: &poolfixture.TypeExpr{
						Kind: "link",
						Link: &poolfixture.TypeLink{TypeQn: poolTypeQN},
					},
				},
			},
		}),
	)
	payload, err := json.Marshal(fixtureTypeSpec)
	if err != nil {
		t.Fatal(err)
	}
	var typeSpec harness.PoolTypeDefSpec
	if err := json.Unmarshal(payload, &typeSpec); err != nil {
		t.Fatal(err)
	}
	//nolint:bodyclose // DecodeJSON owns and closes this response body.
	createdDescription, err := s.api.CreatePoolDescription(t.Context(), harness.CreatePoolDescriptionJSONRequestBody{DescNs: descNS})
	if err != nil {
		t.Fatal(err)
	}
	if createdDescription.StatusCode != http.StatusCreated {
		t.Fatalf("create pool description: status %d", createdDescription.StatusCode)
	}
	description, err := harness.DecodeJSON[poolfixture.DescriptionResponse](createdDescription)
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
	typeDefinition, err := harness.DecodeJSON[poolfixture.TypeDefinitionResponse](createdType)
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
	if _, err := harness.DecodeJSON[poolfixture.TermDeclarationResponse](createdDeclaration); err != nil {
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
	poolExecRef, err := harness.DecodeJSON[poolfixture.ExecutionRootRef](createdExecution)
	if err != nil {
		t.Fatal(err)
	}

	stepped, err := s.api.StepPoolExecution(t.Context(), harness.StepPoolExecutionJSONRequestBody{
		RootRef: harness.AnyExecRootRef{ExecId: poolExecRef.ExecID, ExecRn: poolExecRef.ExecRN},
		PoolExpr: poolTermExpr("acquire", harness.PoolTermAcquireSpec{
			CommPh: poolAssetPH,
			ContExpr: poolTermExpr("hire", harness.PoolTermHireSpec{
				CommPh:   poolAssetPH,
				ProcQn:   closerProcQN,
				ContExpr: poolTermExpr("release", harness.PoolTermReleaseSpec{CommPh: poolAssetPH}),
			}),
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
		PoolExpr: poolTermExpr("accept", harness.PoolTermAcceptSpec{
			CommPh: poolLiabPH,
			ContExpr: poolTermExpr("apply", harness.PoolTermApplySpec{
				CommPh:   poolLiabPH,
				ProcQn:   closerProcQN,
				ContExpr: poolTermExpr("detach", harness.PoolTermDetachSpec{CommPh: poolLiabPH}),
			}),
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
