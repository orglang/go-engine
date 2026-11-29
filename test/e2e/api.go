package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"orglang/go-engine/internal/lib/e2e/api"
)

type generatedAPI struct {
	client     *api.ClientWithResponses
	server     string
	httpClient *http.Client
}

func newGeneratedAPI(server string) (*generatedAPI, error) {
	client, err := api.NewClientWithResponses(server)
	if err != nil {
		return nil, err
	}
	return &generatedAPI{client: client, server: server, httpClient: http.DefaultClient}, nil
}

func responseError(status int, body []byte) error {
	if status >= http.StatusBadRequest {
		return fmt.Errorf("generated API returned %d: %s", status, body)
	}
	return nil
}

func (c *generatedAPI) createPoolDeclaration(spec api.PoolDecSpec) (api.AnyTermRef, error) {
	r, err := c.client.CreatePoolDeclarationWithResponse(context.Background(), spec)
	if err != nil {
		return api.AnyTermRef{}, err
	}
	if err := responseError(r.StatusCode(), r.GetBody()); err != nil {
		return api.AnyTermRef{}, err
	}
	if ref := r.GetJSON201(); ref != nil {
		return *ref, nil
	}
	return api.AnyTermRef{}, errors.New("create pool declaration: empty response")
}

func (c *generatedAPI) createPoolExecution(spec api.AnyEvalSpec) (api.AnyRootRef, error) {
	r, err := c.client.CreatePoolExecutionWithResponse(context.Background(), spec)
	if err != nil {
		return api.AnyRootRef{}, err
	}
	if err := responseError(r.StatusCode(), r.GetBody()); err != nil {
		return api.AnyRootRef{}, err
	}
	if ref := r.GetJSON201(); ref != nil {
		return *ref, nil
	}
	return api.AnyRootRef{}, errors.New("create pool execution: empty response")
}

func (c *generatedAPI) stepPoolExecution(spec api.PoolStepSpec) error {
	r, err := c.client.StepPoolExecutionWithResponse(context.Background(), spec)
	if err != nil {
		return err
	}
	return responseError(r.StatusCode(), r.GetBody())
}

func (c *generatedAPI) createPoolTypeDefinition(spec api.PoolTypeDefSpec) (api.AnyTypeRef, error) {
	programPayload, err := json.Marshal(map[string]string{"type_qn": spec.Qn})
	if err != nil {
		return api.AnyTypeRef{}, err
	}
	programResponse, err := c.httpClient.Post(c.server+"/api/v1/pools/programs", "application/json", bytes.NewReader(programPayload))
	if err != nil {
		return api.AnyTypeRef{}, err
	}
	defer programResponse.Body.Close()
	programBody, err := io.ReadAll(programResponse.Body)
	if err != nil {
		return api.AnyTypeRef{}, err
	}
	if err := responseError(programResponse.StatusCode, programBody); err != nil {
		return api.AnyTypeRef{}, err
	}
	var program struct {
		ProgRef struct {
			ProgID string `json:"prog_id"`
			ProgRN int64  `json:"prog_rn"`
		} `json:"prog_ref"`
	}
	if err := json.Unmarshal(programBody, &program); err != nil {
		return api.AnyTypeRef{}, err
	}

	typePayload, err := json.Marshal(map[string]any{"spec": spec})
	if err != nil {
		return api.AnyTypeRef{}, err
	}
	typeURL := fmt.Sprintf("%s/api/v1/pools/programs/%s/type-definitions", c.server, program.ProgRef.ProgID)
	typeResponse, err := c.httpClient.Post(typeURL, "application/json", bytes.NewReader(typePayload))
	if err != nil {
		return api.AnyTypeRef{}, err
	}
	defer typeResponse.Body.Close()
	typeBody, err := io.ReadAll(typeResponse.Body)
	if err != nil {
		return api.AnyTypeRef{}, err
	}
	if err := responseError(typeResponse.StatusCode, typeBody); err != nil {
		return api.AnyTypeRef{}, err
	}
	var created struct {
		TypeID  string `json:"type_id"`
		ProgRef struct {
			ProgRN int64 `json:"prog_rn"`
		} `json:"prog_ref"`
	}
	if err := json.Unmarshal(typeBody, &created); err != nil {
		return api.AnyTypeRef{}, err
	}
	return api.AnyTypeRef{TypeId: created.TypeID, ProgRn: created.ProgRef.ProgRN}, nil
}
