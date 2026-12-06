package adapter

import (
	"github.com/labstack/echo/v5"
	webapi "orglang/go-engine/internal/app/web/api"
	"strconv"
)

func RegisterGeneratedRoutes(e *echo.Echo, h GeneratedController) error {
	e.POST("/api/v1/pools/descriptions", h.CreatePoolDescription)
	e.POST("/api/v1/pools/descriptions/:descId/type-declarations", func(c *echo.Context) error {
		p, err := poolCreateParams(c)
		if err != nil {
			return err
		}
		return h.CreatePoolTypeDeclaration(c, c.Param("descId"), p)
	})
	e.POST("/api/v1/pools/descriptions/:descId/type-definitions", func(c *echo.Context) error {
		p, err := poolDefParams(c)
		if err != nil {
			return err
		}
		return h.CreatePoolTypeDefinition(c, c.Param("descId"), p)
	})
	e.PATCH("/api/v1/pools/types/:id", func(c *echo.Context) error {
		v, err := parseRevision(c)
		if err != nil {
			return err
		}
		return h.ModifyPoolTypeDefinition(c, c.Param("id"), webapi.ModifyPoolTypeDefinitionParams{Rn: webapi.AnySeqnum(v)})
	})
	e.GET("/api/v1/pools/types/:id/declaration", func(c *echo.Context) error { return h.GetPoolTypeDeclaration(c, c.Param("id")) })
	e.GET("/api/v1/pools/types/:id", func(c *echo.Context) error {
		return h.GetPoolTypeDefinition(c, c.Param("id"), webapi.GetPoolTypeDefinitionParams{})
	})
	return nil
}
func poolCreateParams(c *echo.Context) (webapi.CreatePoolTypeDeclarationParams, error) {
	v, err := parseRevision(c)
	return webapi.CreatePoolTypeDeclarationParams{Rn: webapi.AnySeqnum(v)}, err
}
func poolDefParams(c *echo.Context) (webapi.CreatePoolTypeDefinitionParams, error) {
	v, err := parseRevision(c)
	return webapi.CreatePoolTypeDefinitionParams{Rn: webapi.AnySeqnum(v)}, err
}
func parseRevision(c *echo.Context) (int64, error) {
	v, err := strconv.ParseInt(c.QueryParam("rn"), 10, 64)
	if err != nil || v < 1 {
		return 0, echo.NewHTTPError(400, "invalid description revision")
	}
	return v, nil
}
