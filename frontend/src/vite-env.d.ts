/// <reference types="vite/client" />
interface ImportMetaEnv {
  readonly VITE_AUTH_API_URL: string;
  readonly VITE_EMPLOYEE_API_URL: string;
  readonly VITE_USER_API_URL: string;
  readonly VITE_CATALOG_API_URL: string;
  readonly VITE_HISTORY_API_URL: string;
}
interface ImportMeta {
  readonly env: ImportMetaEnv;
}
