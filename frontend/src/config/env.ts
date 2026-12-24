const trim = (v: string | undefined, fallback: string) => (v || fallback).replace(/\/+$/, "");

export const env = {
  // login, refresh tokens and the employee profile are one service
  userApiUrl: trim(import.meta.env.VITE_USER_API_URL, "http://localhost:8081"),
  catalogApiUrl: trim(import.meta.env.VITE_CATALOG_API_URL, "http://localhost:8083"),
  historyApiUrl: trim(import.meta.env.VITE_HISTORY_API_URL, "http://localhost:8084"),
};
