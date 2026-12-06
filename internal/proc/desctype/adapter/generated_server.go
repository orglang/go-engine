package adapter

import (
	"github.com/labstack/echo/v5"
	webapi "orglang/go-engine/internal/app/web/api"
	"strconv"
)

func RegisterGeneratedRoutes(e *echo.Echo, h GeneratedController) error {
	e.POST("/api/v1/procs/descriptions", h.CreateProcDescription)
	e.POST("/api/v1/procs/descriptions/:descId/type-declarations", func(c *echo.Context) error {
		v, err := parseRevision(c)
		if err != nil {
			return err
		}
		return h.CreateProcessTypeDeclaration(c, c.Param("descId"), webapi.CreateProcessTypeDeclarationParams{Rn: webapi.AnySeqnum(v)})
	})
	e.POST("/api/v1/procs/descriptions/:descId/type-definitions", func(c *echo.Context) error {
		v, err := parseRevision(c)
		if err != nil {
			return err
		}
		return h.CreateProcessTypeDefinition(c, c.Param("descId"), webapi.CreateProcessTypeDefinitionParams{Rn: webapi.AnySeqnum(v)})
	})
	e.PATCH("/api/v1/processes/types/:id", func(c *echo.Context) error {
		v, err := parseRevision(c)
		if err != nil {
			return err
		}
		return h.ModifyProcessTypeDefinition(c, c.Param("id"), webapi.ModifyProcessTypeDefinitionParams{Rn: webapi.AnySeqnum(v)})
	})
	e.GET("/api/v1/processes/types/:id/declaration", func(c *echo.Context) error { return h.GetProcessTypeDeclaration(c, c.Param("id")) })
	e.GET("/api/v1/processes/types/:id", func(c *echo.Context) error {
		return h.GetProcessTypeDefinition(c, c.Param("id"), webapi.GetProcessTypeDefinitionParams{})
	})
	return nil
}
func parseRevision(c *echo.Context) (int64, error) {
	v, err := strconv.ParseInt(c.QueryParam("rn"), 10, 64)
	if err != nil || v < 1 {
		return 0, echo.NewHTTPError(400, "invalid description revision")
	}
	return v, nil
}
