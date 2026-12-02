package handlers

import (
	"acrocuit/internal/auth"
	"acrocuit/internal/logs"
	"acrocuit/internal/models"
	"acrocuit/internal/realtime"
	"acrocuit/schema"
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func publish[T ~string](c *gin.Context, hub *realtime.Hub, spaceGroupId models.SpaceGroupId, eventType realtime.EventType, id T, data any) {
	ctx := context.WithoutCancel(c.Request.Context())
	event := realtime.Event{Type: eventType, Id: string(id), Data: data}

	if err := hub.Publish(ctx, spaceGroupId, event); err != nil {
		logs.Out.Error("failed to publish realtime event", zap.String("type", string(eventType)), zap.Error(err))
	}
}

func (ctr controller) spaceGroupOfSpace(c *gin.Context, spaceId models.SpaceId) (models.SpaceGroupId, bool) {
	userEmail := auth.UserEmail(c)

	space, err := ctr.Spaces.GetSpace(c.Request.Context(), userEmail, spaceId, schema.Spaces_SPACE_GROUP_ID)
	if err != nil {
		handleStorageErr(c, err)
		return "", false
	}

	return space.SpaceGroupId, true
}

func (ctr controller) spaceGroupOfSwitch(c *gin.Context, switchId models.SwitchId) (models.SpaceGroupId, bool) {
	userEmail := auth.UserEmail(c)

	sw, err := ctr.Switches.GetSwitch(c.Request.Context(), userEmail, switchId, schema.Switches_SPACE_GROUP_ID)
	if err != nil {
		handleStorageErr(c, err)
		return "", false
	}

	return sw.SpaceGroupId, true
}

func (ctr controller) spaceGroupOfDevice(c *gin.Context, deviceId models.DeviceId) (models.SpaceGroupId, bool) {
	userEmail := auth.UserEmail(c)

	device, err := ctr.Devices.GetDevice(c.Request.Context(), userEmail, deviceId, schema.Devices_SPACE_ID)
	if err != nil {
		handleStorageErr(c, err)
		return "", false
	}

	return ctr.spaceGroupOfSpace(c, device.SpaceId)
}
