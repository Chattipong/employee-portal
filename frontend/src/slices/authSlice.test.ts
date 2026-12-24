import reducer, { loadInitialState, loggedOut, sessionExpired, sessionNoticeDismissed, tokensReceived } from "./authSlice";
import { makeToken } from "@/test/token";
import { tokenStorage } from "@/utils/storage";

beforeEach(() => sessionStorage.clear());

const tokens = (over: Record<string, unknown> = {}, exp = 3600) => ({ accessToken: makeToken(over, exp), refreshToken: "refresh-1" });

describe("authSlice", () => {
  it("receiving tokens stores them, the user, and persists the session", () => {
    const t = tokens({ role: "admin" });
    const s = reducer(loadInitialState(), tokensReceived(t));
    expect(s.token).toBe(t.accessToken);
    expect(s.refreshToken).toBe("refresh-1");
    expect(s.user?.role).toBe("admin");
    expect(tokenStorage.getAccess()).toBe(t.accessToken);
    expect(tokenStorage.getRefresh()).toBe("refresh-1");
  });

  it("a renewal replaces both tokens (rotation)", () => {
    const first = reducer(loadInitialState(), tokensReceived(tokens()));
    const second = reducer(first, tokensReceived({ accessToken: makeToken(), refreshToken: "refresh-2" }));
    expect(second.refreshToken).toBe("refresh-2");
    expect(tokenStorage.getRefresh()).toBe("refresh-2");
  });

  it("ignores a malformed access token and keeps the current state", () => {
    const signedIn = reducer(loadInitialState(), tokensReceived(tokens()));
    const s = reducer(signedIn, tokensReceived({ accessToken: "not-a-jwt", refreshToken: "x" }));
    expect(s).toEqual(signedIn);
  });

  it("logout clears everything", () => {
    const signedIn = reducer(loadInitialState(), tokensReceived(tokens()));
    expect(reducer(signedIn, loggedOut())).toEqual({ token: null, refreshToken: null, user: null, expiresAt: null, sessionExpired: false });
    expect(tokenStorage.getAccess()).toBeNull();
    expect(tokenStorage.getRefresh()).toBeNull();
  });

  it("session expiry signs out and raises the notice until dismissed", () => {
    const signedIn = reducer(loadInitialState(), tokensReceived(tokens()));
    const expired = reducer(signedIn, sessionExpired());
    expect(expired.token).toBeNull();
    expect(expired.refreshToken).toBeNull();
    expect(expired.sessionExpired).toBe(true);
    expect(reducer(expired, sessionNoticeDismissed()).sessionExpired).toBe(false);
  });

  it("restores a session after a page refresh", () => {
    const t = tokens();
    tokenStorage.set(t.accessToken, t.refreshToken);
    expect(loadInitialState().token).toBe(t.accessToken);
  });

  it("keeps the session when only the access token has expired (the refresh token renews it)", () => {
    const t = tokens({}, -10);
    tokenStorage.set(t.accessToken, t.refreshToken);
    const s = loadInitialState();
    expect(s.refreshToken).toBe("refresh-1");
    expect(s.user).not.toBeNull();
  });

  it("drops a half-stored or garbage session", () => {
    tokenStorage.set(makeToken(), "");
    expect(loadInitialState().token).toBeNull();
    tokenStorage.set("garbage", "r");
    expect(loadInitialState().token).toBeNull();
    expect(tokenStorage.getRefresh()).toBeNull();
  });
});
