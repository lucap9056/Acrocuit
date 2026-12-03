import type {
  Device,
  DeviceId,
  DeviceLink,
  LinkedSwitch,
  LinkInfo,
  Space,
  SpaceGroup,
  SpaceGroupEvent,
  SpaceGroupId,
  SpaceId,
  Switch,
  SwitchId,
  SwitchLink,
  SwitchPanel,
} from "@/api";
import {
  clearCache as clearDeviceSwitchesCache,
  updateCache as updateDeviceSwitchesCache,
  updateEachCache as updateEachDeviceSwitchesCache,
} from "@/lib/cache/device-switches";
import {
  updateCache as updateDevicesCache,
  updateEachCache as updateEachDevicesCache,
} from "@/lib/cache/devices";
import { clearCache as clearSpaceImagesCache } from "@/lib/cache/space-images";
import {
  clearCache as clearSpaceGroupsCache,
  updateCachedSpaceGroups,
} from "@/lib/cache/space-groups";
import { clearSpaceGroupCache, updateCachedSpaces } from "@/lib/cache/spaces";
import {
  updateCache as updateSwitchPanelsCache,
  updateEachCache as updateEachSwitchPanelsCache,
} from "@/lib/cache/switch-panels";
import {
  clearCache as clearSwitchUpstreamsCache,
  updateCache as updateSwitchUpstreamsCache,
  updateEachCache as updateEachSwitchUpstreamsCache,
} from "@/lib/cache/switch-upstreams";
import {
  findCachedSwitch,
  updateCache as updateSwitchesCache,
  updateEachCache as updateEachSwitchesCache,
} from "@/lib/cache/switches";

type Identified = { id: unknown };

const upsert =
  <T extends Identified>(item: T) =>
  (items: T[]) =>
    items.some(({ id }) => id === item.id)
      ? items.map((i) => (i.id === item.id ? item : i))
      : [...items, item];

const without =
  (id: unknown) =>
  <T extends Identified>(items: T[]) =>
    items.filter((i) => i.id !== id);

const withSwitch = (sw: Switch) => (items: LinkedSwitch[]) =>
  items.map((i) => (i.id === sw.id ? { ...sw, link: i.link } : i));

const withLink = (id: SwitchId, link: LinkInfo) => (items: LinkedSwitch[]) =>
  items.map((i) => (i.id === id ? { ...i, link } : i));

const addLinkedSwitch = <K>(
  key: K,
  switchId: SwitchId,
  link: LinkInfo,
  updateLinks: (key: K, change: (items: LinkedSwitch[]) => LinkedSwitch[]) => void,
  clearLinks: (key: K) => void,
) =>
  findCachedSwitch(switchId).then((sw) => {
    if (sw) {
      updateLinks(key, upsert({ ...sw, link }));
    } else {
      clearLinks(key);
    }
  });

export const applySpaceGroupEvent = async (
  spaceGroupId: SpaceGroupId,
  { type, id, data }: SpaceGroupEvent,
) => {
  switch (type) {
    case "space_group.updated":
      await updateCachedSpaceGroups(upsert(data as SpaceGroup));
      return;
    case "space_group.deleted":
      await updateCachedSpaceGroups(without(id));
      return;
    case "space.created":
    case "space.updated":
      await updateCachedSpaces(spaceGroupId, upsert(data as Space));
      return;
    case "space.moved":
      await updateCachedSpaces(spaceGroupId, () => data as Space[]);
      return;
    case "space.deleted":
      await updateCachedSpaces(spaceGroupId, () => data as Space[]);
      clearSpaceImagesCache(id as SpaceId);
      clearDeviceSwitchesCache();
      clearSwitchUpstreamsCache();
      return;
    case "switch_panel.created":
    case "switch_panel.updated": {
      const panel = data as SwitchPanel;
      if (panel.space) {
        updateSwitchPanelsCache(panel.space.id, upsert(panel));
      }
      return;
    }
    case "switch_panel.deleted": {
      const panels = data as SwitchPanel[];
      const spaceId = panels[0]?.space?.id;
      if (spaceId) {
        updateSwitchPanelsCache(spaceId, () => panels);
      } else {
        updateEachSwitchPanelsCache(without(id));
      }
      clearDeviceSwitchesCache();
      clearSwitchUpstreamsCache();
      return;
    }
    case "switch.created":
    case "switch.updated": {
      const sw = data as Switch;
      if (sw.switch_panel) {
        updateSwitchesCache(sw.switch_panel.id, upsert(sw));
      }
      updateEachSwitchUpstreamsCache(withSwitch(sw));
      updateEachDeviceSwitchesCache(withSwitch(sw));
      return;
    }
    case "switch.moved": {
      const switches = data as Switch[];
      const panelId = switches[0]?.switch_panel?.id;
      if (panelId) {
        updateSwitchesCache(panelId, () => switches);
      }
      return;
    }
    case "switch.deleted": {
      const switches = data as Switch[];
      const panelId = switches[0]?.switch_panel?.id;
      if (panelId) {
        updateSwitchesCache(panelId, () => switches);
      } else {
        updateEachSwitchesCache(without(id));
      }
      clearSwitchUpstreamsCache(id as SwitchId);
      updateEachSwitchUpstreamsCache(without(id));
      updateEachDeviceSwitchesCache(without(id));
      return;
    }
    case "switch_upstream.created": {
      const { upstream_switch_id, attributes, attributes_version } =
        data as SwitchLink;
      const link = { attributes, attributes_version };
      await addLinkedSwitch(
        id as SwitchId,
        upstream_switch_id,
        link,
        updateSwitchUpstreamsCache,
        clearSwitchUpstreamsCache,
      );
      return;
    }
    case "switch_upstream.updated": {
      const { upstream_switch_id, attributes, attributes_version } =
        data as SwitchLink;
      const link = { attributes, attributes_version };
      updateSwitchUpstreamsCache(
        id as SwitchId,
        withLink(upstream_switch_id, link),
      );
      return;
    }
    case "switch_upstream.deleted": {
      const { upstream_switch_id } = data as SwitchLink;
      updateSwitchUpstreamsCache(id as SwitchId, without(upstream_switch_id));
      return;
    }
    case "device.created":
    case "device.updated": {
      const device = data as Device;
      if (device.space) {
        updateDevicesCache(device.space.id, upsert(device));
      }
      return;
    }
    case "device.deleted": {
      const devices = data as Device[];
      const spaceId = devices[0]?.space?.id;
      if (spaceId) {
        updateDevicesCache(spaceId, () => devices);
      } else {
        updateEachDevicesCache(without(id));
      }
      clearDeviceSwitchesCache(id as DeviceId);
      return;
    }
    case "device_switch.created": {
      const { switch_id, attributes, attributes_version } = data as DeviceLink;
      const link = { attributes, attributes_version };
      await addLinkedSwitch(
        id as DeviceId,
        switch_id,
        link,
        updateDeviceSwitchesCache,
        clearDeviceSwitchesCache,
      );
      return;
    }
    case "device_switch.updated": {
      const { switch_id, attributes, attributes_version } = data as DeviceLink;
      const link = { attributes, attributes_version };
      updateDeviceSwitchesCache(id as DeviceId, withLink(switch_id, link));
      return;
    }
    case "device_switch.deleted": {
      const { switch_id } = data as DeviceLink;
      updateDeviceSwitchesCache(id as DeviceId, without(switch_id));
      return;
    }
  }
};

export const resyncSpaceGroup = (spaceGroupId: SpaceGroupId) => {
  clearSpaceGroupsCache();
  clearSpaceGroupCache(spaceGroupId);
};
