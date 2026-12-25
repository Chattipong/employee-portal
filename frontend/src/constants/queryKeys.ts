/** React Query cache keys shared between hooks. */
export const PROFILE_KEY = ["profile", "me"] as const;
/** Every list of one catalog resource lives under this key, so one invalidation refreshes them all. */
export const catalogKey = (kind: string) => ["catalog", kind] as const;
