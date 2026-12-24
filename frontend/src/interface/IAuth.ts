export type Role = "employee" | "admin";

export interface ILoginRequest {
  email: string;
  password: string;
}

/** POST /api/v1/auth/login and /api/v1/auth/refresh */
export interface ILoginResponse {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number; // seconds
}

export interface ITokens {
  accessToken: string;
  refreshToken: string;
}

/** Identity read from the JWT claims. */
export interface IAuthUser {
  userId: string;
  employeeId: string;
  role: Role;
}

export interface IApiError {
  error: string;
}
