package schema

import (
	_ "embed"
	"io"
)

//go:embed "postgres/functions.sql"
var rawFunctions string

const (
	baseFunc                        = "func"
	baseOutResult                   = "o_result"
	baseOutID                       = "o_id"
	baseOutName                     = "o_name"
	baseOutSpaceGroupID             = "o_space_group_id"
	baseOutSwitchPanelID            = "o_switch_panel_id"
	baseOutDisplayOrder             = "o_display_order"
	baseOutAttributes               = "o_attributes"
	baseOutAttributesVersion        = "o_attributes_version"
	baseOutBackgroundImageUpdatedAt = "o_background_image_updated_at"
	baseOutSpacesRevision           = "o_spaces_revision"
	baseOutSwitchesRevision         = "o_switches_revision"
	baseErrSelfReference            = "err_self_reference"
	baseErrCycleDetected            = "err_cycle_detected"
	baseErrNotFound                 = "err_not_found"
	baseErrOrderMismatch            = "err_order_mismatch"

	FnMoveSpace                               = "fn_move_space"
	FnMoveSpace_O_ID                          = baseOutID
	FnMoveSpace_O_NAME                        = baseOutName
	FnMoveSpace_O_SPACE_GROUP_ID              = baseOutSpaceGroupID
	FnMoveSpace_O_DISPLAY_ORDER               = baseOutDisplayOrder
	FnMoveSpace_O_BACKGROUND_IMAGE_UPDATED_AT = baseOutBackgroundImageUpdatedAt
	FnMoveSpace_O_SPACES_REVISION             = baseOutSpacesRevision
	FnMoveSpace_ERR_ORDER_MISMATCH            = "AC004"

	FnDelSpace                               = "fn_del_space"
	FnDelSpace_O_ID                          = baseOutID
	FnDelSpace_O_NAME                        = baseOutName
	FnDelSpace_O_SPACE_GROUP_ID              = baseOutSpaceGroupID
	FnDelSpace_O_DISPLAY_ORDER               = baseOutDisplayOrder
	FnDelSpace_O_BACKGROUND_IMAGE_UPDATED_AT = baseOutBackgroundImageUpdatedAt
	FnDelSpace_O_SPACES_REVISION             = baseOutSpacesRevision
	FnDelSpace_ERR_NOT_FOUND                 = "AC003"

	FnMoveSwitch                      = "fn_move_switch"
	FnMoveSwitch_O_ID                 = baseOutID
	FnMoveSwitch_O_NAME               = baseOutName
	FnMoveSwitch_O_SWITCH_PANEL_ID    = baseOutSwitchPanelID
	FnMoveSwitch_O_SPACE_GROUP_ID     = baseOutSpaceGroupID
	FnMoveSwitch_O_DISPLAY_ORDER      = baseOutDisplayOrder
	FnMoveSwitch_O_ATTRIBUTES         = baseOutAttributes
	FnMoveSwitch_O_SWITCHES_REVISION  = baseOutSwitchesRevision
	FnMoveSwitch_O_ATTRIBUTES_VERSION = baseOutAttributesVersion
	FnMoveSwitch_ERR_ORDER_MISMATCH   = "AC004"

	FnDelSwitch                      = "fn_del_switch"
	FnDelSwitch_O_ID                 = baseOutID
	FnDelSwitch_O_NAME               = baseOutName
	FnDelSwitch_O_SWITCH_PANEL_ID    = baseOutSwitchPanelID
	FnDelSwitch_O_SPACE_GROUP_ID     = baseOutSpaceGroupID
	FnDelSwitch_O_DISPLAY_ORDER      = baseOutDisplayOrder
	FnDelSwitch_O_ATTRIBUTES         = baseOutAttributes
	FnDelSwitch_O_SWITCHES_REVISION  = baseOutSwitchesRevision
	FnDelSwitch_O_ATTRIBUTES_VERSION = baseOutAttributesVersion
	FnDelSwitch_ERR_NOT_FOUND        = "AC003"

	FnAddSwitchUpstream                        = "fn_add_switch_upstream"
	FnAddSwitchUpstream_O_UPSTREAM_SWITCH_ID   = "o_upstream_switch_id"
	FnAddSwitchUpstream_O_DOWNSTREAM_SWITCH_ID = "o_downstream_switch_id"
	FnAddSwitchUpstream_O_ATTRIBUTES           = baseOutAttributes
	FnAddSwitchUpstream_O_ATTRIBUTES_VERSION   = baseOutAttributesVersion
	FnAddSwitchUpstream_ERR_SELF_REFERENCE     = "AC001"
	FnAddSwitchUpstream_ERR_CYCLE_DETECTED     = "AC002"

	FnAddDeviceSwitch          = "fn_add_device_switch"
	FnAddDeviceSwitch_O_RESULT = baseOutResult
)

const (
	FnMoveSpace_OUTPUTS = FnMoveSpace_O_ID + "," + FnMoveSpace_O_NAME + "," + FnMoveSpace_O_SPACE_GROUP_ID + "," +
		FnMoveSpace_O_DISPLAY_ORDER + "," + FnMoveSpace_O_BACKGROUND_IMAGE_UPDATED_AT + "," + FnMoveSpace_O_SPACES_REVISION

	FnDelSpace_OUTPUTS = FnDelSpace_O_ID + "," + FnDelSpace_O_NAME + "," + FnDelSpace_O_SPACE_GROUP_ID + "," +
		FnDelSpace_O_DISPLAY_ORDER + "," + FnDelSpace_O_BACKGROUND_IMAGE_UPDATED_AT + "," + FnDelSpace_O_SPACES_REVISION

	FnMoveSwitch_OUTPUTS = FnMoveSwitch_O_ID + "," + FnMoveSwitch_O_NAME + "," + FnMoveSwitch_O_SWITCH_PANEL_ID + "," +
		FnMoveSwitch_O_SPACE_GROUP_ID + "," + FnMoveSwitch_O_DISPLAY_ORDER + "," + FnMoveSwitch_O_ATTRIBUTES + "," + FnMoveSwitch_O_SWITCHES_REVISION + "," + FnMoveSwitch_O_ATTRIBUTES_VERSION

	FnDelSwitch_OUTPUTS = FnDelSwitch_O_ID + "," + FnDelSwitch_O_NAME + "," + FnDelSwitch_O_SWITCH_PANEL_ID + "," +
		FnDelSwitch_O_SPACE_GROUP_ID + "," + FnDelSwitch_O_DISPLAY_ORDER + "," + FnDelSwitch_O_ATTRIBUTES + "," + FnDelSwitch_O_SWITCHES_REVISION + "," + FnDelSwitch_O_ATTRIBUTES_VERSION

	FnAddSwitchUpstream_OUTPUTS = FnAddSwitchUpstream_O_UPSTREAM_SWITCH_ID + "," + FnAddSwitchUpstream_O_DOWNSTREAM_SWITCH_ID + "," + FnAddSwitchUpstream_O_ATTRIBUTES + "," + FnAddSwitchUpstream_O_ATTRIBUTES_VERSION
)

func init() {
	funcMap[FnMoveSpace] = func() map[string]string {
		return map[string]string{
			baseFunc:                                  FnMoveSpace,
			FnMoveSpace_O_ID:                          FnMoveSpace_O_ID,
			FnMoveSpace_O_NAME:                        FnMoveSpace_O_NAME,
			FnMoveSpace_O_SPACE_GROUP_ID:              FnMoveSpace_O_SPACE_GROUP_ID,
			FnMoveSpace_O_DISPLAY_ORDER:               FnMoveSpace_O_DISPLAY_ORDER,
			FnMoveSpace_O_BACKGROUND_IMAGE_UPDATED_AT: FnMoveSpace_O_BACKGROUND_IMAGE_UPDATED_AT,
			FnMoveSpace_O_SPACES_REVISION:             FnMoveSpace_O_SPACES_REVISION,
			baseErrOrderMismatch:                      FnMoveSpace_ERR_ORDER_MISMATCH,
		}
	}
	funcMap[FnDelSpace] = func() map[string]string {
		return map[string]string{
			baseFunc:                                 FnDelSpace,
			FnDelSpace_O_ID:                          FnDelSpace_O_ID,
			FnDelSpace_O_NAME:                        FnDelSpace_O_NAME,
			FnDelSpace_O_SPACE_GROUP_ID:              FnDelSpace_O_SPACE_GROUP_ID,
			FnDelSpace_O_DISPLAY_ORDER:               FnDelSpace_O_DISPLAY_ORDER,
			FnDelSpace_O_BACKGROUND_IMAGE_UPDATED_AT: FnDelSpace_O_BACKGROUND_IMAGE_UPDATED_AT,
			FnDelSpace_O_SPACES_REVISION:             FnDelSpace_O_SPACES_REVISION,
			baseErrNotFound:                          FnDelSpace_ERR_NOT_FOUND,
		}
	}
	funcMap[FnMoveSwitch] = func() map[string]string {
		return map[string]string{
			baseFunc:                          FnMoveSwitch,
			FnMoveSwitch_O_ID:                 FnMoveSwitch_O_ID,
			FnMoveSwitch_O_NAME:               FnMoveSwitch_O_NAME,
			FnMoveSwitch_O_SWITCH_PANEL_ID:    FnMoveSwitch_O_SWITCH_PANEL_ID,
			FnMoveSwitch_O_SPACE_GROUP_ID:     FnMoveSwitch_O_SPACE_GROUP_ID,
			FnMoveSwitch_O_DISPLAY_ORDER:      FnMoveSwitch_O_DISPLAY_ORDER,
			FnMoveSwitch_O_ATTRIBUTES:         FnMoveSwitch_O_ATTRIBUTES,
			FnMoveSwitch_O_SWITCHES_REVISION:  FnMoveSwitch_O_SWITCHES_REVISION,
			FnMoveSwitch_O_ATTRIBUTES_VERSION: FnMoveSwitch_O_ATTRIBUTES_VERSION,
			baseErrOrderMismatch:              FnMoveSwitch_ERR_ORDER_MISMATCH,
		}
	}
	funcMap[FnDelSwitch] = func() map[string]string {
		return map[string]string{
			baseFunc:                         FnDelSwitch,
			FnDelSwitch_O_ID:                 FnDelSwitch_O_ID,
			FnDelSwitch_O_NAME:               FnDelSwitch_O_NAME,
			FnDelSwitch_O_SWITCH_PANEL_ID:    FnDelSwitch_O_SWITCH_PANEL_ID,
			FnDelSwitch_O_SPACE_GROUP_ID:     FnDelSwitch_O_SPACE_GROUP_ID,
			FnDelSwitch_O_DISPLAY_ORDER:      FnDelSwitch_O_DISPLAY_ORDER,
			FnDelSwitch_O_ATTRIBUTES:         FnDelSwitch_O_ATTRIBUTES,
			FnDelSwitch_O_SWITCHES_REVISION:  FnDelSwitch_O_SWITCHES_REVISION,
			FnDelSwitch_O_ATTRIBUTES_VERSION: FnDelSwitch_O_ATTRIBUTES_VERSION,
			baseErrNotFound:                  FnDelSwitch_ERR_NOT_FOUND,
		}
	}
	funcMap[FnAddSwitchUpstream] = func() map[string]string {
		return map[string]string{
			baseFunc:                                   FnAddSwitchUpstream,
			FnAddSwitchUpstream_O_UPSTREAM_SWITCH_ID:   FnAddSwitchUpstream_O_UPSTREAM_SWITCH_ID,
			FnAddSwitchUpstream_O_DOWNSTREAM_SWITCH_ID: FnAddSwitchUpstream_O_DOWNSTREAM_SWITCH_ID,
			FnAddSwitchUpstream_O_ATTRIBUTES:           FnAddSwitchUpstream_O_ATTRIBUTES,
			FnAddSwitchUpstream_O_ATTRIBUTES_VERSION:   FnAddSwitchUpstream_O_ATTRIBUTES_VERSION,
			baseErrSelfReference:                       FnAddSwitchUpstream_ERR_SELF_REFERENCE,
			baseErrCycleDetected:                       FnAddSwitchUpstream_ERR_CYCLE_DETECTED,
		}
	}
	funcMap[FnAddDeviceSwitch] = func() map[string]string {
		return map[string]string{
			baseFunc:                   FnAddDeviceSwitch,
			FnAddDeviceSwitch_O_RESULT: FnAddDeviceSwitch_O_RESULT,
		}
	}
}

func RenderFunctions(wr io.Writer) error {
	return render("functions", rawFunctions, wr)
}
