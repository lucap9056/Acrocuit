import type {
  Attributes,
  AuthSession,
  Ref,
  Switch,
  SwitchPanelId,
} from "@/api";
import api, { ApiError } from "@/api";
import { clearCache as clearDeviceSwitchesCache } from "@/lib/cache/device-switches";
import { clearCache as clearDevicesCache } from "@/lib/cache/devices";
import { createListCache } from "@/lib/cache/list-cache";
import { clearCache as clearSwitchUpstreamsCache } from "@/lib/cache/switch-upstreams";

type CompleteSwitch = Switch & { switch_panel: Ref<SwitchPanelId> };

const cache = createListCache<SwitchPanelId, Switch>(
  api.switchPanels.getSwitches,
);

export const clearCache = cache.clear;

export const updateCache = cache.update;

export const updateEachCache = cache.updateAll;

export const findCachedSwitch = cache.find;

export const fetchSwitches = cache.fetch;

export const watchSwitches = cache.watch;

export const addSwitch = (s: AuthSession, panel: SwitchPanelId, name: string) =>
  cache.add(s, panel, api.switchPanels.addSwitch(s, panel, name));

export const renameSwitch = (
  s: AuthSession,
  sw: CompleteSwitch,
  name: string,
) =>
  cache
    .replace(
      s,
      sw.switch_panel.id,
      api.switches.updateSwitchName(s, sw.id, name),
    )
    .then((switches) => {
      clearSwitchUpstreamsCache();
      return switches;
    });

export const setSwitchAttributes = (
  s: AuthSession,
  sw: CompleteSwitch,
  attributes: Attributes,
) => {
  const updated = api.switches.updateSwitchAttributes(
    s,
    sw.id,
    attributes,
    sw.attributes_version,
  );

  return cache.replace(s, sw.switch_panel.id, updated).then(
    (switches) => {
      clearSwitchUpstreamsCache();
      return switches;
    },
    (err) => {
      if (err instanceof ApiError && err.status === 409) {
        clearCache(sw.switch_panel.id);
      }
      throw err;
    },
  );
};

export const moveSwitch = (
  s: AuthSession,
  sw: CompleteSwitch,
  displayOrder: number,
) => {
  const panel = sw.switch_panel.id;

  return api.switches
    .updateSwitchOrder(s, sw.id, displayOrder, sw.display_order)
    .then(
      (switches) => cache.set(panel, switches),
      (err) => {
        if (err instanceof ApiError && err.status === 409) {
          clearCache(panel);
        }
        throw err;
      },
    );
};

export const removeSwitch = (s: AuthSession, sw: CompleteSwitch) =>
  api.switches.deleteSwitch(s, sw.id).then((switches) => {
    clearDevicesCache();
    clearDeviceSwitchesCache();
    clearSwitchUpstreamsCache();
    return cache.set(sw.switch_panel.id, switches);
  });
