import type { Attributes, AuthSession, SwitchId } from "@/api";
import api, { ApiError } from "@/api";
import { createListCache } from "@/lib/cache/list-cache";

const cache = createListCache(api.switches.getSwitchUpstreams);

export const clearCache = cache.clear;

export const updateCache = cache.update;

export const updateEachCache = cache.updateAll;

export const fetchSwitchUpstreams = cache.fetch;

export const watchSwitchUpstreams = cache.watch;

export const addSwitchUpstream = (
  s: AuthSession,
  sw: SwitchId,
  upstream: SwitchId,
) =>
  api.switches.addSwitchUpstream(s, sw, upstream).then(() => {
    cache.clear(sw);
    return cache.fetch(s, sw);
  });

export const setSwitchUpstreamAttributes = (
  s: AuthSession,
  sw: SwitchId,
  upstream: SwitchId,
  attributes: Attributes,
  attributesVersion: number,
) => {
  const cached = cache.fetch(s, sw);
  const updated = api.switches.updateSwitchUpstream(
    s,
    sw,
    upstream,
    attributes,
    attributesVersion,
  );

  return Promise.all([cached, updated]).then(
    ([items, { attributes, attributes_version }]) =>
      cache.set(
        sw,
        items.map((i) =>
          i.id === upstream
            ? { ...i, link: { attributes, attributes_version } }
            : i,
        ),
      ),
    (err) => {
      if (err instanceof ApiError && err.status === 409) {
        cache.clear(sw);
      }
      throw err;
    },
  );
};

export const removeSwitchUpstream = (
  s: AuthSession,
  sw: SwitchId,
  upstream: SwitchId,
) =>
  cache.remove(
    s,
    sw,
    upstream,
    api.switches.deleteSwitchUpstream(s, sw, upstream),
  );
