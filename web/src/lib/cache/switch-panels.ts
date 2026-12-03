import type {
  Attributes,
  AuthSession,
  Position,
  Ref,
  SpaceId,
  SwitchPanel,
} from "@/api";
import api, { ApiError } from "@/api";
import { clearCache as clearDeviceSwitchesCache } from "@/lib/cache/device-switches";
import { clearCache as clearDevicesCache } from "@/lib/cache/devices";
import { createListCache } from "@/lib/cache/list-cache";
import { clearCache as clearSwitchUpstreamsCache } from "@/lib/cache/switch-upstreams";
import { clearCache as clearSwitchesCache } from "@/lib/cache/switches";

type CompleteSwitchPanel = SwitchPanel & { space: Ref<SpaceId> };

const cache = createListCache<SpaceId, SwitchPanel>(api.spaces.getSwitchPanels);

export const clearCache = cache.clear;

export const updateCache = cache.update;

export const updateEachCache = cache.updateAll;

export const fetchSwitchPanels = cache.fetch;

export const watchSwitchPanels = cache.watch;

export const addSwitchPanel = (
  s: AuthSession,
  space: SpaceId,
  name: string,
  position?: Position,
) => cache.add(s, space, api.spaces.addSwitchPanel(s, space, name, position));

export const renameSwitchPanel = (
  s: AuthSession,
  panel: CompleteSwitchPanel,
  name: string,
) =>
  cache.replace(
    s,
    panel.space.id,
    api.switchPanels.updateSwitchPanelName(s, panel.id, name),
  );

export const setSwitchPanelAttributes = (
  s: AuthSession,
  panel: CompleteSwitchPanel,
  attributes: Attributes,
) => {
  const updated = api.switchPanels.updateSwitchPanelAttributes(
    s,
    panel.id,
    attributes,
    panel.attributes_version,
  );

  return cache.replace(s, panel.space.id, updated).catch((err) => {
    if (err instanceof ApiError && err.status === 409) {
      clearCache(panel.space.id);
    }
    throw err;
  });
};

export const setSwitchPanelPosition = (
  s: AuthSession,
  panel: CompleteSwitchPanel,
  position: Position,
) =>
  cache.replace(
    s,
    panel.space.id,
    api.switchPanels.updateSwitchPanelPosition(s, panel.id, position),
  );

export const removeSwitchPanel = (s: AuthSession, panel: CompleteSwitchPanel) =>
  cache
    .remove(
      s,
      panel.space.id,
      panel.id,
      api.switchPanels.deleteSwitchPanel(s, panel.id),
    )
    .then((switchPanels) => {
      clearSwitchesCache();
      clearDevicesCache();
      clearDeviceSwitchesCache();
      clearSwitchUpstreamsCache();
      return switchPanels;
    });
