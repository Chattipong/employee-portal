import { createSlice, PayloadAction } from "@reduxjs/toolkit";
import { IAuthUser, ITokens } from "@/interface/IAuth";
import { parseToken } from "@/utils/jwt";
import { tokenStorage } from "@/utils/storage";

export interface AuthState {
  token: string | null; // access token
  refreshToken: string | null;
  user: IAuthUser | null;
  expiresAt: number | null;
  /** true after the server ended a session we held: login shows a notice. */
  sessionExpired: boolean;
}

const signedOut: AuthState = { token: null, refreshToken: null, user: null, expiresAt: null, sessionExpired: false };

const fromTokens = ({ accessToken, refreshToken }: ITokens): AuthState | null => {
  const claims = parseToken(accessToken);
  if (!claims) return null;
  const { expiresAt, ...user } = claims;
  return { token: accessToken, refreshToken, user, expiresAt, sessionExpired: false };
};

/**
 * Restores the session after a page refresh. An expired access token is fine
 * as long as a refresh token exists: the first request renews it.
 */
export function loadInitialState(): AuthState {
  const access = tokenStorage.getAccess();
  const refresh = tokenStorage.getRefresh();
  const state = access && refresh ? fromTokens({ accessToken: access, refreshToken: refresh }) : null;
  if (!state) {
    tokenStorage.clear();
    return signedOut;
  }
  return state;
}

const authSlice = createSlice({
  name: "auth",
  initialState: loadInitialState,
  reducers: {
    /** After login or a token refresh. */
    tokensReceived(_state, action: PayloadAction<ITokens>) {
      const next = fromTokens(action.payload);
      if (!next) return _state; // malformed token: keep the current state
      tokenStorage.set(action.payload.accessToken, action.payload.refreshToken);
      return next;
    },
    loggedOut() {
      tokenStorage.clear();
      return signedOut;
    },
    sessionExpired() {
      tokenStorage.clear();
      return { ...signedOut, sessionExpired: true };
    },
    sessionNoticeDismissed(state) {
      state.sessionExpired = false;
    },
  },
});

export const { tokensReceived, loggedOut, sessionExpired, sessionNoticeDismissed } = authSlice.actions;
export default authSlice.reducer;

type WithAuth = { auth: AuthState };
export const selectIsAuthenticated = (s: WithAuth) => s.auth.token !== null;
export const selectUser = (s: WithAuth) => s.auth.user;
export const selectToken = (s: WithAuth) => s.auth.token;
export const selectRefreshToken = (s: WithAuth) => s.auth.refreshToken;
export const selectSessionExpired = (s: WithAuth) => s.auth.sessionExpired;
