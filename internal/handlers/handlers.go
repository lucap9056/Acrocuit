package handlers

import (
	"acrocuit/internal/options"
	"acrocuit/internal/realtime"
	"acrocuit/internal/storage"

	"github.com/gin-gonic/gin"
)

type controller struct {
	*storage.Storage
	hub     *realtime.Hub
	options *options.Options
}

func New(g *gin.Engine, s *storage.Storage, hub *realtime.Hub, requireIdentity gin.HandlerFunc, opts *options.Options) {
	base := controller{s, hub, opts}

	{
		r := g.Group("api/meta")
		metaHandlers(r, base)
	}

	protected := g.Group("api")
	protected.Use(requireIdentity)

	{
		r := protected.Group("space-groups")
		spaceGroupsHandlers(r, base)
	}

	{
		r := protected.Group("spaces")
		spacesHandlers(r, base)
	}

	{
		r := protected.Group("switch-panels")
		switchPanelsHandlers(r, base)
	}

	{
		r := protected.Group("switches")
		switchesHandlers(r, base)
	}

	{
		r := protected.Group("devices")
		devicesHandlers(r, base)
	}

	webHandlers(g)
}
