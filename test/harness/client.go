package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	ogen "orglang/go-engine/internal/app/web/api/ogen"
)

type Client struct {
	client *ogen.Client
}

type Response struct {
	StatusCode int
	Body       io.ReadCloser
	data       any
}

func NewAPIClient(baseURL string, client *http.Client) (*Client, error) {
	opts := []ogen.ClientOption{}
	if client != nil {
		opts = append(opts, ogen.WithClient(client))
	}
	c, err := ogen.NewClient(baseURL, opts...)
	if err != nil {
		return nil, err
	}
	return &Client{client: c}, nil
}

func response(status int, data any) *Response {
	return &Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(nil)), data: data}
}

func DecodeJSON[T any](resp *Response) (v T, err error) {
	defer func() { err = errorsJoin(err, resp.Body.Close()) }()
	b, err := json.Marshal(resp.data)
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(b, &v)
	return v, err
}

func errorsJoin(a, b error) error {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return errors.Join(a, b)
}


func (c *Client) CreatePoolDescription(ctx context.Context, req ogen.PoolCreateDescriptionRequest) (*Response, error) {
	v, err := c.client.CreatePoolDescription(ctx, &req)
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) CreatePoolTypeDeclaration(ctx context.Context, id string, p ogen.CreatePoolTypeDeclarationParams, req ogen.PoolCreateTypeDeclarationRequest) (*Response, error) {
	v, err := c.client.CreatePoolTypeDeclaration(ctx, &req, ogen.CreatePoolTypeDeclarationParams{DescId: ogen.AnyIdentity(id), Rn: p.Rn})
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) GetPoolTypeDeclaration(ctx context.Context, id string) (*Response, error) {
	v, err := c.client.GetPoolTypeDeclaration(ctx, ogen.GetPoolTypeDeclarationParams{ID: ogen.AnyIdentity(id)})
	if err != nil {
		return nil, err
	}
	return response(http.StatusOK, v), nil
}
func (c *Client) CreatePoolTypeDefinition(ctx context.Context, id string, p ogen.CreatePoolTypeDefinitionParams, req ogen.PoolCreateTypeDefinitionRequest) (*Response, error) {
	v, err := c.client.CreatePoolTypeDefinition(ctx, &req, ogen.CreatePoolTypeDefinitionParams{DescId: ogen.AnyIdentity(id), Rn: p.Rn})
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) CreatePoolTermDeclaration(ctx context.Context, id string, p ogen.CreatePoolTermDeclarationParams, req ogen.PoolCreateTermDeclarationRequest) (*Response, error) {
	v, err := c.client.CreatePoolTermDeclaration(ctx, &req, ogen.CreatePoolTermDeclarationParams{DescId: ogen.AnyIdentity(id), Rn: p.Rn})
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) CreatePoolExecution(ctx context.Context, req ogen.AnyEvalSpec) (*Response, error) {
	v, err := c.client.CreatePoolExecution(ctx, &req)
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) StepPoolExecution(ctx context.Context, req ogen.PoolStepSpec) (*Response, error) {
	if err := c.client.StepPoolExecution(ctx, &req); err != nil {
		return nil, err
	}
	return response(http.StatusNoContent, nil), nil
}
func (c *Client) CreateProcDescription(ctx context.Context, req ogen.ProcCreateDescriptionRequest) (*Response, error) {
	v, err := c.client.CreateProcDescription(ctx, &req)
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) CreateProcessTypeDeclaration(ctx context.Context, id string, p ogen.CreateProcessTypeDeclarationParams, req ogen.ProcCreateTypeDeclarationRequest) (*Response, error) {
	v, err := c.client.CreateProcessTypeDeclaration(ctx, &req, ogen.CreateProcessTypeDeclarationParams{DescId: ogen.AnyIdentity(id), Rn: p.Rn})
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) GetProcessTypeDeclaration(ctx context.Context, id string) (*Response, error) {
	v, err := c.client.GetProcessTypeDeclaration(ctx, ogen.GetProcessTypeDeclarationParams{ID: ogen.AnyIdentity(id)})
	if err != nil {
		return nil, err
	}
	return response(http.StatusOK, v), nil
}
func (c *Client) CreateProcessTypeDefinition(ctx context.Context, id string, p ogen.CreateProcessTypeDefinitionParams, req ogen.ProcCreateTypeDefinitionRequest) (*Response, error) {
	v, err := c.client.CreateProcessTypeDefinition(ctx, &req, ogen.CreateProcessTypeDefinitionParams{DescId: ogen.AnyIdentity(id), Rn: p.Rn})
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}
func (c *Client) GetProcessTypeDefinition(ctx context.Context, id string) (*Response, error) {
	v, err := c.client.GetProcessTypeDefinition(ctx, ogen.GetProcessTypeDefinitionParams{ID: ogen.AnyIdentity(id)})
	if err != nil {
		return nil, err
	}
	return response(http.StatusOK, v), nil
}
func (c *Client) CreateProcessTermDeclaration(ctx context.Context, id string, p ogen.CreateProcessTermDeclarationParams, req ogen.ProcCreateTermDeclarationRequest) (*Response, error) {
	v, err := c.client.CreateProcessTermDeclaration(ctx, &req, ogen.CreateProcessTermDeclarationParams{DescId: ogen.AnyIdentity(id), Rn: p.Rn})
	if err != nil {
		return nil, err
	}
	return response(http.StatusCreated, v), nil
}

func SetPoolTermAcquireSpec(dst *PoolTermExprSpec, v PoolTermAcquireSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermAcquireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermHireSpec(dst *PoolTermExprSpec, v PoolTermHireSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermHireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermReleaseSpec(dst *PoolTermExprSpec, v PoolTermReleaseSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermReleaseSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermAcceptSpec(dst *PoolTermExprSpec, v PoolTermAcceptSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermAcceptSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermApplySpec(dst *PoolTermExprSpec, v PoolTermApplySpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermApplySpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetPoolTermDetachSpec(dst *PoolTermExprSpec, v PoolTermDetachSpec) error {
	var sum ogen.PoolTermExprSpecSum
	sum.SetPoolTermDetachSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func SetProcTypeOneSpec(dst *ProcTypeExprSpec, v ProcTypeOneSpec) error {
	var sum ogen.ProcTypeExprSpecSum
	sum.SetProcTypeOneSpec(v)
	dst.SetOneOf(sum)
	return nil
}

func SetPoolTypeOneSpec(dst *PoolTypeExprSpec, v PoolTypeOneSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeOneSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeLinkSpec(dst *PoolTypeExprSpec, v PoolTypeLinkSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeLinkSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeUpSpec(dst *PoolTypeExprSpec, v PoolTypeUpSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeUpSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeDownSpec(dst *PoolTypeExprSpec, v PoolTypeDownSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeDownSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypeWithSpec(dst *PoolTypeExprSpec, v PoolTypeWithSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypeWithSpec(v)
	dst.SetOneOf(sum)
}
func SetPoolTypePlusSpec(dst *PoolTypeExprSpec, v PoolTypePlusSpec) {
	var sum ogen.PoolTypeExprSpecSum
	sum.SetPoolTypePlusSpec(v)
	dst.SetOneOf(sum)
}
