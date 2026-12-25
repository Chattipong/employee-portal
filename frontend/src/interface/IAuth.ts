export type Role = "employee" | "admin";

export interface ILoginRequest {
  email: string;
  password: string;
}

/** POST /api/v1/auth/login and /api/v1/auth/refresh */
export interface ILoginResponse {
  accessToken: string;
  refreshToken: string;
  tokenType: string;
  expiresIn: number; // seconds
}

export interface ITokens {
  accessToken: string;
  refreshToken: string;
}

/** Identity read from the JWT claims. */
export interface IAuthUser {
  userId: string;
  role: Role;
}
