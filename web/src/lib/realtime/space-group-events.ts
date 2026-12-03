import type { AuthSession, SpaceGroupEvent, SpaceGroupId } from "@/api";
import api, { ApiError, AuthError } from "@/api";
import { unwrapApiResponse } from "@/api/response";

const retryDelayMs = 3_000;
const handoverLeadMs = 30_000;
const expiresAtHeader = "X-Events-Expires-At";
const unrecoverableStatuses = [401, 403, 404];

export interface SpaceGroupEventHandlers {
  onevent: (event: SpaceGroupEvent) => void;
  onreconnect: () => void;
}

interface Connection {
  response: Response;
  expiresAt: number;
  close: () => void;
}

const parseData = (block: string) =>
  block
    .split("\n")
    .filter((line) => line.startsWith("data:"))
    .map((line) => line.slice("data:".length).replace(/^ /, ""))
    .join("\n");

const readEvents = async (
  response: Response,
  onevent: (event: SpaceGroupEvent) => void,
) => {
  const reader = response.body
    ?.pipeThrough(new TextDecoderStream())
    .getReader();
  if (!reader) {
    return;
  }

  let buffered = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) {
      return;
    }

    buffered += value;
    const blocks = buffered.split("\n\n");
    buffered = blocks.pop() ?? "";
    for (const block of blocks) {
      const data = parseData(block);
      if (data) {
        onevent(JSON.parse(data) as SpaceGroupEvent);
      }
    }
  }
};

const wait = (ms: number, signal: AbortSignal) =>
  new Promise<void>((resolve) => {
    const done = () => {
      clearTimeout(timer);
      signal.removeEventListener("abort", done);
      resolve();
    };
    const timer = setTimeout(done, ms);
    signal.addEventListener("abort", done, { once: true });
  });

const isUnrecoverable = (err: unknown) =>
  err instanceof AuthError ||
  (err instanceof ApiError && unrecoverableStatuses.includes(err.status));

const connect = async (
  s: AuthSession,
  spaceGroupId: SpaceGroupId,
  signal: AbortSignal,
): Promise<Connection> => {
  const controller = new AbortController();
  const connectionSignal = AbortSignal.any([signal, controller.signal]);
  const response = await api.spaceGroups.streamEvents(
    s,
    spaceGroupId,
    connectionSignal,
  );
  if (!response.ok) {
    await unwrapApiResponse(response);
  }

  const rawExpiresAt = response.headers.get(expiresAtHeader) ?? "";
  const expiresAt = Date.parse(rawExpiresAt);
  return { response, expiresAt, close: () => controller.abort() };
};

const connectUntil = async (
  s: AuthSession,
  spaceGroupId: SpaceGroupId,
  accept: (connection: Connection) => boolean,
  signal: AbortSignal,
) => {
  while (!signal.aborted) {
    try {
      const connection = await connect(s, spaceGroupId, signal);
      if (accept(connection)) {
        return connection;
      }
      connection.close();
    } catch (err) {
      if (signal.aborted || isUnrecoverable(err)) {
        throw err;
      }
      console.error(err);
    }
    await wait(retryDelayMs, signal);
  }
};

const never = new Promise<never>(() => {});

export const subscribeSpaceGroupEvents = async (
  s: AuthSession,
  spaceGroupId: SpaceGroupId,
  { onevent, onreconnect }: SpaceGroupEventHandlers,
  signal: AbortSignal,
) => {
  if (s.kind === "local") {
    return;
  }

  const anyConnection = () => true;
  let connection: Connection | undefined;
  try {
    connection = await connectUntil(s, spaceGroupId, anyConnection, signal);
    while (connection) {
      const current = connection;
      const isNewer = (next: Connection) => next.expiresAt > current.expiresAt;

      const handoverController = new AbortController();
      const handoverSignal = AbortSignal.any([
        signal,
        handoverController.signal,
      ]);
      const handoverDelay = Math.max(
        current.expiresAt - handoverLeadMs - Date.now(),
        retryDelayMs,
      );
      const handover = Number.isFinite(handoverDelay)
        ? wait(handoverDelay, handoverSignal).then(() =>
            connectUntil(s, spaceGroupId, isNewer, handoverSignal),
          )
        : never;
      // The race may be decided by the stream ending first; this keeps a later handover rejection from going unhandled.
      handover.catch(() => {});

      const ended = readEvents(current.response, onevent).catch(() => {});
      const next = await Promise.race([handover, ended]);
      current.close();
      if (next) {
        connection = next;
        continue;
      }

      handoverController.abort();
      connection = await connectUntil(s, spaceGroupId, anyConnection, signal);
      if (connection) {
        onreconnect();
      }
    }
  } catch (err) {
    if (!signal.aborted) {
      console.error(err);
    }
  } finally {
    connection?.close();
  }
};
