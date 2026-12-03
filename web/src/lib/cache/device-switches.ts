import type { Attributes, AuthSession, DeviceId, SwitchId } from "@/api";
import api, { ApiError } from "@/api";
import { createListCache } from "@/lib/cache/list-cache";

const cache = createListCache(api.devices.getDeviceSwitches);

export const clearCache = cache.clear;

export const updateCache = cache.update;

export const updateEachCache = cache.updateAll;

export const fetchDeviceSwitches = cache.fetch;

export const watchDeviceSwitches = cache.watch;

export const addDeviceSwitch = (
  s: AuthSession,
  device: DeviceId,
  sw: SwitchId,
) =>
  api.devices.addDeviceSwitch(s, device, sw).then(() => {
    cache.clear(device);
    return cache.fetch(s, device);
  });

export const setDeviceSwitchAttributes = (
  s: AuthSession,
  device: DeviceId,
  sw: SwitchId,
  attributes: Attributes,
  attributesVersion: number,
) => {
  const cached = cache.fetch(s, device);
  const updated = api.devices.updateDeviceSwitch(
    s,
    device,
    sw,
    attributes,
    attributesVersion,
  );

  return Promise.all([cached, updated]).then(
    ([items, { attributes, attributes_version }]) =>
      cache.set(
        device,
        items.map((i) =>
          i.id === sw ? { ...i, link: { attributes, attributes_version } } : i,
        ),
      ),
    (err) => {
      if (err instanceof ApiError && err.status === 409) {
        cache.clear(device);
      }
      throw err;
    },
  );
};

export const removeDeviceSwitch = (
  s: AuthSession,
  device: DeviceId,
  sw: SwitchId,
) => cache.remove(s, device, sw, api.devices.deleteDeviceSwitch(s, device, sw));
