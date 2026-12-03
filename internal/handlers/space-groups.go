package handlers

import (
	"acrocuit/internal/auth"
	"acrocuit/internal/models"
	"acrocuit/internal/realtime"
	"acrocuit/internal/response"
	"acrocuit/schema"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type spaceGroupsController struct {
	controller
}

const (
	eventsKeepAliveInterval = 30 * time.Second
	eventsMaxLifetime       = time.Hour
	eventsExpiresAtHeader   = "X-Events-Expires-At"

	paramSpaceGroupID = "spaceGroupId"
	routeSpaceGroupID = ":" + paramSpaceGroupID
)

func spaceGroupsHandlers(r *gin.RouterGroup, base controller) {
	ctr := &spaceGroupsController{base}

	r.GET("", requireUser, ctr.GetSpaceGroups)
	r.POST("", requireUser, ctr.AddSpaceGroup)
	r.GET(routeSpaceGroupID, ctr.GetSpaceGroup)
	r.PUT(routeSpaceGroupID, requireUser, ctr.EditSpaceGroupName)
	r.DELETE(routeSpaceGroupID, requireUser, ctr.DelSpaceGroup)
	r.GET(routeSpaceGroupID+"/events", ctr.StreamEvents)

	r.GET(routeSpaceGroupID+"/spaces", ctr.GetSpaces)
	r.POST(routeSpaceGroupID+"/spaces", requireUser, ctr.AddSpace)

	spaceGroupACLsHandlers(r, ctr)
}

type spaceGroupNameRequest struct {
	Name string `json:"name" binding:"required,min=1,max=255"`
}

func (ctr *spaceGroupsController) GetSpaceGroups(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	include := c.Query("include")

	spaceGroups, err := ctr.SpaceGroups.GetSpaceGroups(c.Request.Context(), userEmail, include)
	if err != nil {
		handleStorageErr(c, err)
		return
	}

	response.OK(c, spaceGroups)
}

func (ctr *spaceGroupsController) AddSpaceGroup(c *gin.Context) {
	userEmail := auth.UserEmail(c)

	var req spaceGroupNameRequest
	if !bindJSON(c, &req) {
		return
	}

	id, err := ctr.SpaceGroups.AddSpaceGroup(c.Request.Context(), userEmail, req.Name)
	if err != nil {
		handleStorageErr(c, err)
		return
	}

	response.OK(c, models.SpaceGroup{Id: id, Name: req.Name, Role: schema.SpaceGroupACLs_ROLE_OWNER})
}

func (ctr *spaceGroupsController) GetSpaceGroup(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	spaceGroupId, ok := uuidParam[models.SpaceGroupId](c, paramSpaceGroupID)
	if !ok {
		return
	}
	include := c.Query("include")

	spaceGroup, err := ctr.SpaceGroups.GetSpaceGroup(c.Request.Context(), userEmail, spaceGroupId, include)
	if err != nil {
		handleStorageErr(c, err)
		return
	}

	response.OK(c, spaceGroup)
}

func (ctr *spaceGroupsController) EditSpaceGroupName(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	spaceGroupId, ok := uuidParam[models.SpaceGroupId](c, paramSpaceGroupID)
	if !ok {
		return
	}

	var req spaceGroupNameRequest
	if !bindJSON(c, &req) {
		return
	}

	spaceGroup, err := ctr.SpaceGroups.EditSpaceGroupName(c.Request.Context(), userEmail, spaceGroupId, req.Name)
	if err != nil {
		handleStorageErr(c, err)
		return
	}

	publish(c, ctr.hub, spaceGroupId, realtime.SpaceGroupUpdated, spaceGroupId, spaceGroup)

	response.OK(c, spaceGroup)
}

func (ctr *spaceGroupsController) DelSpaceGroup(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	spaceGroupId, ok := uuidParam[models.SpaceGroupId](c, paramSpaceGroupID)
	if !ok {
		return
	}

	if err := ctr.SpaceGroups.DelSpaceGroup(c.Request.Context(), userEmail, spaceGroupId); err != nil {
		handleStorageErr(c, err)
		return
	}

	publish(c, ctr.hub, spaceGroupId, realtime.SpaceGroupDeleted, spaceGroupId, nil)

	response.Empty(c, http.StatusOK)
}

func (ctr *spaceGroupsController) GetSpaces(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	spaceGroupId, ok := uuidParam[models.SpaceGroupId](c, paramSpaceGroupID)
	if !ok {
		return
	}

	if _, err := ctr.SpaceGroups.GetSpaceGroup(c.Request.Context(), userEmail, spaceGroupId, "id"); err != nil {
		handleStorageErr(c, err)
		return
	}

	include := c.Query("include")
	spaces, err := ctr.Spaces.GetSpaces(c.Request.Context(), userEmail, spaceGroupId, include)
	if err != nil {
		handleStorageErr(c, err)
		return
	}

	response.OK(c, spaces)
}

type createSpaceRequest struct {
	Name string `json:"name" binding:"required,min=1,max=255"`
}

func (ctr *spaceGroupsController) AddSpace(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	spaceGroupId, ok := uuidParam[models.SpaceGroupId](c, paramSpaceGroupID)
	if !ok {
		return
	}

	var req createSpaceRequest
	if !bindJSON(c, &req) {
		return
	}

	space, err := ctr.Spaces.AddSpace(c.Request.Context(), userEmail, spaceGroupId, req.Name)
	if err != nil {
		handleStorageErr(c, err)
		return
	}

	publish(c, ctr.hub, spaceGroupId, realtime.SpaceCreated, space.Id, space)

	response.OK(c, space)
}

func (ctr *spaceGroupsController) StreamEvents(c *gin.Context) {
	userEmail := auth.UserEmail(c)
	spaceGroupId, ok := uuidParam[models.SpaceGroupId](c, paramSpaceGroupID)
	if !ok {
		return
	}

	if _, err := ctr.SpaceGroups.GetSpaceGroup(c.Request.Context(), userEmail, spaceGroupId, "id"); err != nil {
		handleStorageErr(c, err)
		return
	}

	events, unsubscribe, err := ctr.hub.Listen(spaceGroupId)
	if err != nil {
		internalError(c, err)
		return
	}
	defer unsubscribe()

	deadline := time.Now().Add(eventsMaxLifetime)
	if expiresAt, ok := auth.ExpiresAt(c); ok && expiresAt.Before(deadline) {
		deadline = expiresAt
	}
	ctx, cancel := context.WithDeadline(c.Request.Context(), deadline)
	defer cancel()

	header := c.Writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	// nginx buffers proxied responses by default, which would hold events back until the buffer fills.
	header.Set("X-Accel-Buffering", "no")
	header.Set(eventsExpiresAtHeader, deadline.UTC().Format(time.RFC3339))
	c.Status(http.StatusOK)
	c.Writer.Flush()

	keepAlive := time.NewTicker(eventsKeepAliveInterval)
	defer keepAlive.Stop()

	for {
		select {
		case payload, open := <-events:
			if !open {
				return
			}
			fmt.Fprintf(c.Writer, "data: %s\n\n", payload)
		case <-keepAlive.C:
			fmt.Fprint(c.Writer, ": keep-alive\n\n")
		case <-ctx.Done():
			return
		}
		c.Writer.Flush()
	}
}
