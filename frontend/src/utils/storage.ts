const ACCESS = "employee-portal.access";
const REFRESH = "employee-portal.refresh";

const safe = <T>(fn: () => T, fallback: T): T => {
  try {
    return fn();
  } catch {
    return fallback; // storage unavailable: the session just won't survive a refresh
  }
};

// sessionStorage: survives a page refresh, gone when the tab closes.
export const tokenStorage = {
  getAccess: () => safe(() => sessionStorage.getItem(ACCESS), null),
  getRefresh: () => safe(() => sessionStorage.getItem(REFRESH), null),
  set(access: string, refresh: string): void {
    safe(() => {
      sessionStorage.setItem(ACCESS, access);
      sessionStorage.setItem(REFRESH, refresh);
    }, undefined);
  },
  clear(): void {
    safe(() => {
      sessionStorage.removeItem(ACCESS);
      sessionStorage.removeItem(REFRESH);
    }, undefined);
  },
};
