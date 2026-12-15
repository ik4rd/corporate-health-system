import { afterEach, expect, it, vi } from "vitest";

import { api, onSessionExpired } from "./api";
import type { Me } from "./types";

const me: Me = {
  id: "1",
  email: "insurer@example.org",
  role: "INSURER",
  member_id: null,
  member_external_id: null,
  organization: { id: "2", name: "Demo", slug: "demo" },
};
const unauthorized = () =>
  Response.json(
    { error: { code: "EXPIRED", message: "Expired" } },
    { status: 401 },
  );

afterEach(() => {
  vi.unstubAllGlobals();
});

it("shares a refresh across concurrent 401s including a late response from the old token", async () => {
  const late = Promise.withResolvers<Response>();
  let refreshes = 0;
  vi.stubGlobal("fetch", async (url: string, init: RequestInit) => {
    if (url === "/api/v1/auth/refresh") {
      expect(init).toMatchObject({ method: "POST", credentials: "include" });
      refreshes++;
      return Response.json(me);
    }
    if (!refreshes) return url.endsWith("/me") ? late.promise : unauthorized();
    return Response.json(url.endsWith("/me") ? me : { items: [] });
  });

  const delayed = api.me();
  await expect(
    Promise.all([api.insurerPrograms(), api.scenarios()]),
  ).resolves.toEqual([{ items: [] }, { items: [] }]);
  late.resolve(unauthorized());
  await expect(delayed).resolves.toEqual(me);
  expect(refreshes).toBe(1);
});

it("preserves the retried request's error and fields instead of throwing the first 401", async () => {
  const error = {
    code: "INVALID",
    message: "Invalid input",
    fields: { department: "Invalid" },
  };
  const fetch = vi
    .fn()
    .mockResolvedValueOnce(unauthorized())
    .mockResolvedValueOnce(Response.json(me))
    .mockResolvedValueOnce(Response.json({ error }, { status: 422 }));
  vi.stubGlobal("fetch", fetch);

  await expect(api.cohorts({ department: "X" })).rejects.toMatchObject({
    status: 422,
    ...error,
  });
  expect(fetch.mock.calls[2][0]).toBe("/api/v1/employer/cohorts?department=X");
});

it("expires the session once for a failed shared refresh, without retrying either request", async () => {
  const fetch = vi.fn(async () => unauthorized());
  vi.stubGlobal("fetch", fetch);
  const expired = vi.fn();
  const unsubscribe = onSessionExpired(expired);
  try {
    await Promise.all(
      [api.insurerPrograms(), api.scenarios()].map((request) =>
        expect(request).rejects.toMatchObject({ status: 401, code: "EXPIRED" }),
      ),
    );
    expect(fetch).toHaveBeenCalledTimes(3);
    expect(expired).toHaveBeenCalledTimes(1);
  } finally {
    unsubscribe();
  }
});

it("never replays an old request under a new login", async () => {
  const late = Promise.withResolvers<Response>();
  const fetch = vi
    .fn()
    .mockReturnValueOnce(late.promise)
    .mockImplementation(async () => Response.json(me));
  vi.stubGlobal("fetch", fetch);
  const request = api.completeSurvey();
  await api.demoLogin("INSURER");
  late.resolve(unauthorized());
  await expect(request).rejects.toMatchObject({ status: 401 });
  expect(fetch).toHaveBeenCalledTimes(2);
});

it("orders logout after an in-flight refresh and skips the old retry", async () => {
  const started = Promise.withResolvers<void>();
  const refresh = Promise.withResolvers<Response>();
  const fetch = vi.fn(async (url: string) => {
    if (url.endsWith("/refresh")) {
      started.resolve();
      return refresh.promise;
    }
    return url.endsWith("/logout")
      ? new Response(null, { status: 204 })
      : unauthorized();
  });
  vi.stubGlobal("fetch", fetch);
  const request = api.me();
  await started.promise;
  const logout = api.logout();
  const callsBeforeRefreshSettled = fetch.mock.calls.length;
  refresh.resolve(Response.json(me));
  await Promise.all([
    logout,
    expect(request).rejects.toMatchObject({ status: 401 }),
  ]);
  expect(callsBeforeRefreshSettled).toBe(2);
  expect(fetch.mock.calls.map(([url]) => url)).toEqual([
    "/api/v1/me",
    "/api/v1/auth/refresh",
    "/api/v1/auth/logout",
  ]);
});
