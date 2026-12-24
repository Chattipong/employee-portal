import axios, { AxiosError, AxiosInstance, InternalAxiosRequestConfig } from "axios";
import { env } from "@/config/env";
import { IApiError, ILoginResponse, ITokens } from "@/interface/IAuth";

const make = (baseURL: string): AxiosInstance =>
  axios.create({ baseURL, headers: { Accept: "application/json" }, timeout: 15_000 });

// One instance per backend service. Login, refresh and profile share the user service.
export const userApi = make(env.userApiUrl);
export const catalogApi = make(env.catalogApiUrl);
export const historyApi = make(env.historyApiUrl);

const all = [userApi, catalogApi, historyApi];

const REFRESH_PATH = "/api/v1/auth/refresh";

export interface AuthHooks {
  getToken: () => string | null;
  getRefreshToken: () => string | null;
  onTokens: (t: ITokens) => void;
  /** The session cannot be renewed: sign the user out. */
  onUnauthorized: () => void;
}

type Retriable = InternalAxiosRequestConfig & { _retried?: boolean };

/**
 * - Attaches the bearer token to every request.
 * - On a 401 for an authenticated request, renews the tokens once (concurrent
 *   401s share one refresh call) and replays the request.
 * - If renewing fails, signs the user out.
 * A 401 on a request that carried no token (wrong password at login) is left alone.
 */
export function setupAxios(hooks: AuthHooks) {
  let inflight: Promise<string | null> | null = null;

  const renew = (): Promise<string | null> => {
    inflight ??= (async () => {
      const refreshToken = hooks.getRefreshToken();
      if (!refreshToken) return null;
      try {
        // a bare axios call: it must not run through these interceptors
        const { data } = await axios.post<ILoginResponse>(`${env.userApiUrl}${REFRESH_PATH}`, { refresh_token: refreshToken });
        hooks.onTokens({ accessToken: data.access_token, refreshToken: data.refresh_token });
        return data.access_token;
      } catch {
        return null;
      }
    })().finally(() => {
      inflight = null;
    });
    return inflight;
  };

  all.forEach((api) => {
    api.interceptors.request.use((config) => {
      const token = hooks.getToken();
      if (token) config.headers.Authorization = `Bearer ${token}`;
      return config;
    });
    api.interceptors.response.use(
      (res) => res,
      async (err: AxiosError) => {
        const cfg = err.config as Retriable | undefined;
        if (err.response?.status !== 401 || !cfg?.headers?.Authorization) return Promise.reject(err);
        if (cfg._retried) {
          hooks.onUnauthorized();
          return Promise.reject(err);
        }
        const fresh = await renew();
        if (!fresh) {
          hooks.onUnauthorized();
          return Promise.reject(err);
        }
        cfg._retried = true;
        cfg.headers.Authorization = `Bearer ${fresh}`;
        return api.request(cfg);
      },
    );
  });
}

/** Message from the backend's `{"error": "..."}` body, if there is one. */
export function getApiErrorMessage(err: unknown): string | undefined {
  if (axios.isAxiosError<IApiError>(err)) return err.response?.data?.error;
  return undefined;
}

export const isUnauthorized = (err: unknown) => axios.isAxiosError(err) && err.response?.status === 401;
