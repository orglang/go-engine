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

func Setogen.PoolTermAcquireSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermAcquireSpec) error {
	var sum ogen.ogen.PoolTermExprSpecSum
	sum.Setogen.PoolTermAcquireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func Setogen.PoolTermHireSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermHireSpec) error {
	var sum ogen.ogen.PoolTermExprSpecSum
	sum.Setogen.PoolTermHireSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func Setogen.PoolTermReleaseSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermReleaseSpec) error {
	var sum ogen.ogen.PoolTermExprSpecSum
	sum.Setogen.PoolTermReleaseSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func Setogen.PoolTermAcceptSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermAcceptSpec) error {
	var sum ogen.ogen.PoolTermExprSpecSum
	sum.Setogen.PoolTermAcceptSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func Setogen.PoolTermApplySpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermApplySpec) error {
	var sum ogen.ogen.PoolTermExprSpecSum
	sum.Setogen.PoolTermApplySpec(v)
	dst.SetOneOf(sum)
	return nil
}
func Setogen.PoolTermDetachSpec(dst *ogen.PoolTermExprSpec, v ogen.PoolTermDetachSpec) error {
	var sum ogen.ogen.PoolTermExprSpecSum
	sum.Setogen.PoolTermDetachSpec(v)
	dst.SetOneOf(sum)
	return nil
}
func Setogen.ProcTypeOneSpec(dst *ogen.ProcTypeExprSpec, v ogen.ProcTypeOneSpec) error {
	var sum ogen.ogen.ProcTypeExprSpecSum
	sum.Setogen.ProcTypeOneSpec(v)
	dst.SetOneOf(sum)
	return nil
}

func Setogen.PoolTypeOneSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeOneSpec) {
	var sum ogen.ogen.PoolTypeExprSpecSum
	sum.Setogen.PoolTypeOneSpec(v)
	dst.SetOneOf(sum)
}
func Setogen.PoolTypeLinkSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeLinkSpec) {
	var sum ogen.ogen.PoolTypeExprSpecSum
	sum.Setogen.PoolTypeLinkSpec(v)
	dst.SetOneOf(sum)
}
func Setogen.PoolTypeUpSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeUpSpec) {
	var sum ogen.ogen.PoolTypeExprSpecSum
	sum.Setogen.PoolTypeUpSpec(v)
	dst.SetOneOf(sum)
}
func Setogen.PoolTypeDownSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeDownSpec) {
	var sum ogen.ogen.PoolTypeExprSpecSum
	sum.Setogen.PoolTypeDownSpec(v)
	dst.SetOneOf(sum)
}
func Setogen.PoolTypeWithSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypeWithSpec) {
	var sum ogen.ogen.PoolTypeExprSpecSum
	sum.Setogen.PoolTypeWithSpec(v)
	dst.SetOneOf(sum)
}
func Setogen.PoolTypePlusSpec(dst *ogen.PoolTypeExprSpec, v ogen.PoolTypePlusSpec) {
	var sum ogen.ogen.PoolTypeExprSpecSum
	sum.Setogen.PoolTypePlusSpec(v)
	dst.SetOneOf(sum)
}
