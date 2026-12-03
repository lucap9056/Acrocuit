import type {
  Attributes,
  AuthSession,
  Device,
  Position,
  Ref,
  SpaceId,
} from "@/api";
import api, { ApiError } from "@/api";
import { clearCache as clearDeviceSwitchesCache } from "@/lib/cache/device-switches";
import { createListCache } from "@/lib/cache/list-cache";

type CompleteDevice = Device & { space: Ref<SpaceId> };

const cache = createListCache<SpaceId, Device>(api.spaces.getDevices);

export const clearCache = cache.clear;

export const updateCache = cache.update;

export const updateEachCache = cache.updateAll;

export const fetchDevices = cache.fetch;

export const watchDevices = cache.watch;

export const addDevice = (
  s: AuthSession,
  space: SpaceId,
  name: string,
  position?: Position,
) => cache.add(s, space, api.spaces.addDevice(s, space, name, position));

export const renameDevice = (
  s: AuthSession,
  device: CompleteDevice,
  name: string,
) =>
  cache.replace(
    s,
    device.space.id,
    api.devices.updateDeviceName(s, device.id, name),
  );

export const setDeviceAttributes = (
  s: AuthSession,
  device: CompleteDevice,
  attributes: Attributes,
) => {
  const updated = api.devices.updateDeviceAttributes(
    s,
    device.id,
    attributes,
    device.attributes_version,
  );

  return cache.replace(s, device.space.id, updated).catch((err) => {
    if (err instanceof ApiError && err.status === 409) {
      clearCache(device.space.id);
    }
    throw err;
  });
};

export const setDevicePosition = (
  s: AuthSession,
  device: CompleteDevice,
  position: Position,
) =>
  cache.replace(
    s,
    device.space.id,
    api.devices.updateDevicePosition(s, device.id, position),
  );

export const removeDevice = (s: AuthSession, device: CompleteDevice) =>
  cache
    .remove(
      s,
      device.space.id,
      device.id,
      api.devices.deleteDevice(s, device.id),
    )
    .then((devices) => {
      clearDeviceSwitchesCache(device.id);
      return devices;
    });
