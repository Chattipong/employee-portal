import global from "./path.config/global";

/** URLs for navigate()/<Link>/<Route>; each one is read from path.config/global.ts. */
export const PATH = {
  LOGIN: global.LOGIN.PATH,
  HOME: global.HOME.PATH,
  PROFILE: global.PROFILE.PATH,
  PROFILE_EDIT: global.PROFILE_EDIT.PATH,
  HISTORY: global.HISTORY.PATH,
  MANAGE_CATALOG: global.MANAGE_CATALOG.PATH,
} as const;

/** Who may open each route ("*" = any signed-in user). */
export const PERMISSION = {
  MANAGE_CATALOG: global.MANAGE_CATALOG.PERMISSION,
} as const;

export const canAccess = (permission: string, role?: string) => permission === "*" || permission === role;
