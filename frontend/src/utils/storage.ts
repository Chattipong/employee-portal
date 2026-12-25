import { ACCESS_TOKEN_KEY, REFRESH_TOKEN_KEY } from "@/constants/auth";

const safe = <T>(fn: () => T, fallback: T): T => {
  try {
    return fn();
  } catch {
    return fallback; // storage unavailable: the session just won't survive a refresh
  }
};

// sessionStorage: survives a page refresh, gone when the tab closes.
export const tokenStorage = {
  getAccess: () => safe(() => sessionStorage.getItem(ACCESS_TOKEN_KEY), null),
  getRefresh: () => safe(() => sessionStorage.getItem(REFRESH_TOKEN_KEY), null),
  set(access: string, refresh: string): void {
    safe(() => {
      sessionStorage.setItem(ACCESS_TOKEN_KEY, access);
      sessionStorage.setItem(REFRESH_TOKEN_KEY, refresh);
    }, undefined);
  },
  clear(): void {
    safe(() => {
      sessionStorage.removeItem(ACCESS_TOKEN_KEY);
      sessionStorage.removeItem(REFRESH_TOKEN_KEY);
    }, undefined);
  },
};
