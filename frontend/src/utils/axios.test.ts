import axios, { AxiosAdapter, AxiosResponse, InternalAxiosRequestConfig } from "axios";
import { vi } from "vitest";
import { getApiErrorMessage, setupAxios, unwrap, userApi } from "./axios";
import { env } from "@/config/env";

type Handler = (cfg: InternalAxiosRequestConfig) => { status: number; data?: unknown };

/** Replaces the network: every request goes through `handler`. */
function fakeNetwork(handler: Handler): { calls: InternalAxiosRequestConfig[] } {
  const calls: InternalAxiosRequestConfig[] = [];
  const adapter: AxiosAdapter = async (cfg) => {
    calls.push(cfg);
    const { status, data } = handler(cfg);
    const res: AxiosResponse = { status, data, statusText: "", headers: {}, config: cfg };
    if (status >= 400) throw Object.assign(new Error(`status ${status}`), { isAxiosError: true, config: cfg, response: res });
    return res;
  };
  userApi.defaults.adapter = adapter;
  axios.defaults.adapter = adapter; // the bare refresh call
  return { calls };
}

const state = { access: "old-access", refresh: "old-refresh" as string | null };
const onTokens = vi.fn((t: { accessToken: string; refreshToken: string }) => {
  state.access = t.accessToken;
  state.refresh = t.refreshToken;
});
const onUnauthorized = vi.fn();

setupAxios({ getToken: () => state.access, getRefreshToken: () => state.refresh, onTokens, onUnauthorized });

beforeEach(() => {
  state.access = "old-access";
  state.refresh = "old-refresh";
  onTokens.mockClear();
  onUnauthorized.mockClear();
});

const renewed = { status: 200, data: { code: "S200", message: "Success.", data: { accessToken: "new-access", refreshToken: "new-refresh" } } };
const isRefresh = (c: InternalAxiosRequestConfig) => c.url?.endsWith("/api/v1/auth/refresh");

describe("axios auth", () => {
  it("attaches the bearer token", async () => {
    const net = fakeNetwork(() => ({ status: 200, data: {} }));
    await userApi.get("/x");
    expect(net.calls[0].headers.Authorization).toBe("Bearer old-access");
  });

  it("renews the tokens on a 401 and replays the request with the new token", async () => {
    const net = fakeNetwork((c) => {
      if (isRefresh(c)) return renewed;
      return c.headers.Authorization === "Bearer new-access" ? { status: 200, data: { ok: true } } : { status: 401 };
    });
    const res = await userApi.get("/profile");
    expect(res.data).toEqual({ ok: true });
    expect(onTokens).toHaveBeenCalledWith({ accessToken: "new-access", refreshToken: "new-refresh" });
    expect(JSON.parse(net.calls.find(isRefresh)!.data)).toEqual({ refreshToken: "old-refresh" });
    expect(onUnauthorized).not.toHaveBeenCalled();
  });

  it("names the current session on an email change, also after a renewal", async () => {
    const net = fakeNetwork((c) => {
      if (isRefresh(c)) return renewed;
      return c.headers.Authorization === "Bearer new-access" ? { status: 200, data: {} } : { status: 401 };
    });
    await userApi.patch("/api/v1/auth/me/email", {});
    const changes = net.calls.filter((c) => !isRefresh(c));
    expect(changes[changes.length - 1].headers["X-Refresh-Token"]).toBe("new-refresh");
    await userApi.get("/x");
    expect(net.calls[net.calls.length - 1].headers["X-Refresh-Token"]).toBeUndefined();
  });

  it("several requests failing together share one refresh call", async () => {
    const net = fakeNetwork((c) => {
      if (isRefresh(c)) return renewed;
      return c.headers.Authorization === "Bearer new-access" ? { status: 200, data: {} } : { status: 401 };
    });
    await Promise.all([userApi.get("/a"), userApi.get("/b"), userApi.get("/c")]);
    expect(net.calls.filter(isRefresh)).toHaveLength(1);
  });

  it("signs out when the refresh token is rejected", async () => {
    fakeNetwork((c) => (isRefresh(c) ? { status: 401 } : { status: 401 }));
    await expect(userApi.get("/profile")).rejects.toBeTruthy();
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
    expect(onTokens).not.toHaveBeenCalled();
  });

  it("signs out when there is no refresh token", async () => {
    state.refresh = null;
    const net = fakeNetwork(() => ({ status: 401 }));
    await expect(userApi.get("/profile")).rejects.toBeTruthy();
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
    expect(net.calls.filter(isRefresh)).toHaveLength(0);
  });

  it("does not loop: a request that still gets 401 after renewal signs out", async () => {
    const net = fakeNetwork((c) => (isRefresh(c) ? renewed : { status: 401 }));
    await expect(userApi.get("/profile")).rejects.toBeTruthy();
    expect(net.calls.filter(isRefresh)).toHaveLength(1);
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });

  it("leaves other errors alone", async () => {
    fakeNetwork(() => ({ status: 500 }));
    await expect(userApi.get("/x")).rejects.toBeTruthy();
    expect(onUnauthorized).not.toHaveBeenCalled();
    expect(onTokens).not.toHaveBeenCalled();
  });

  it("does not treat a wrong password (no token sent) as an expired session", async () => {
    state.access = "";
    const net = fakeNetwork(() => ({ status: 401 }));
    await expect(userApi.post("/api/v1/auth/login", {})).rejects.toBeTruthy();
    expect(onUnauthorized).not.toHaveBeenCalled();
    expect(net.calls.filter(isRefresh)).toHaveLength(0);
  });

  it("refreshes against the user service", async () => {
    const net = fakeNetwork((c) => (isRefresh(c) ? renewed : c.headers.Authorization === "Bearer new-access" ? { status: 200 } : { status: 401 }));
    await userApi.get("/x");
    expect(net.calls.find(isRefresh)!.url).toBe(`${env.userApiUrl}/api/v1/auth/refresh`);
  });
});

describe("response envelope", () => {
  const pagination = { page: 2, pageSize: 10, totalPage: 3, totalCount: 21 };

  it("hands hooks the data of a successful answer", async () => {
    fakeNetwork(() => ({ status: 200, data: { code: "S200", message: "Success.", data: { id: "u1" } } }));
    expect((await userApi.get("/x")).data).toEqual({ id: "u1" });
  });

  it("turns a paged answer into items + pagination", async () => {
    fakeNetwork(() => ({ status: 200, data: { code: "S200", message: "Success.", data: [{ id: "a" }], pagination } }));
    expect((await userApi.get("/x")).data).toEqual({ items: [{ id: "a" }], pagination });
  });

  it("leaves bodies that are not envelopes alone", () => {
    expect(unwrap({ status: "ok" })).toEqual({ status: "ok" });
    expect(unwrap(null)).toBeNull();
    expect(unwrap([1, 2])).toEqual([1, 2]);
  });

  it("reads the message of a failed answer", async () => {
    fakeNetwork(() => ({ status: 409, data: { code: "E409", message: "Skill name already exists", data: null } }));
    const err = await userApi.get("/x").catch((e) => e);
    expect(getApiErrorMessage(err)).toBe("Skill name already exists");
  });
});
