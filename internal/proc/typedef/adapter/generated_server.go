package adapter

import (
	"github.com/labstack/echo/v5"

	webapi "orglang/go-engine/internal/app/web/api"
)

const processTypeDefinitionsRoute = "/api/v1/processes/types"
const createProcDescriptionRoute = "/api/v1/procs/descriptions"
const createProcTypeDefinitionRoute = "/api/v1/procs/descriptions/:descId/type-definitions"

type generatedRouteFilter struct {
	webapi.EchoRouter
}

func (r generatedRouteFilter) CONNECT(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}

func (r generatedRouteFilter) DELETE(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}

func (r generatedRouteFilter) GET(path string, h echo.HandlerFunc, m ...echo.MiddlewareFunc) echo.RouteInfo {
	if path != processTypeDefinitionsRoute+"/:id" {
		return echo.RouteInfo{}
	}
	return r.EchoRouter.GET(path, h, m...)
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

func (r generatedRouteFilter) POST(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}

func (r generatedRouteFilter) PUT(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}

func (r generatedRouteFilter) TRACE(string, echo.HandlerFunc, ...echo.MiddlewareFunc) echo.RouteInfo {
	return echo.RouteInfo{}
}

func RegisterGeneratedRoutes(e *echo.Echo, h GeneratedController) error {
	webapi.RegisterHandlers(generatedRouteFilter{EchoRouter: e}, generatedServer{handler: h})
	e.POST(createProcDescriptionRoute, h.CreateProcDescription)
	e.POST(createProcTypeDefinitionRoute, h.CreateProcessTypeDefinition)
	return nil
}

type generatedServer struct {
	webapi.ServerInterface
	handler GeneratedController
}

func (s generatedServer) GetProcessTypeDefinition(c *echo.Context, id string, params webapi.GetProcessTypeDefinitionParams) error {
	return s.handler.GetProcessTypeDefinition(c, id, params)
}
