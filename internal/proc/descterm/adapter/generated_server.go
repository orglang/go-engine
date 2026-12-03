package adapter

import (
	"github.com/labstack/echo/v5"
	webapi "orglang/go-engine/internal/app/web/api"
)

type generatedRouteFilter struct{ webapi.EchoRouter }

func (r generatedRouteFilter) CONNECT(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) DELETE(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) GET(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) echo.RouteInfo {
	switch path {
	case "/api/v1/processes/declarations/:id", "/api/v1/processes/:id/definition":
		return r.EchoRouter.GET(path, h, m...)
	}
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) HEAD(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) OPTIONS(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) PATCH(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) POST(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) echo.RouteInfo {
	switch path {
	case "/api/v1/procs/descriptions/:descId/term-declarations", "/api/v1/procs/descriptions/:descId/term-definitions":
		return r.EchoRouter.POST(path, h, m...)
	}
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) PUT(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}
func (r generatedRouteFilter) TRACE(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}

type generatedServer struct {
	webapi.ServerInterface
	handler GeneratedController
}

func (s generatedServer) CreateProcessTermDeclaration(c *echo.Context, id string, p webapi.CreateProcessTermDeclarationParams) error {
	return s.handler.CreateProcessTermDeclaration(c, id, p)
}
func (s generatedServer) GetProcessDeclaration(c *echo.Context, id string, p webapi.GetProcessDeclarationParams) error {
	return s.handler.GetProcessDeclaration(c, id, p)
}
func (s generatedServer) GetProcessDefinition(c *echo.Context, id string, p webapi.GetProcessDefinitionParams) error {
	return s.handler.GetProcessDefinition(c, id, p)
}
func (s generatedServer) CreateProcessTermDefinition(c *echo.Context, id string, p webapi.CreateProcessTermDefinitionParams) error {
	return s.handler.CreateProcessTermDefinition(c, id, p)
}

func RegisterGeneratedRoutes(e *echo.Echo, h GeneratedController) error {
	webapi.RegisterHandlers(generatedRouteFilter{EchoRouter: e}, generatedServer{handler: h})
	return nil
}
