/** Backend paths used in more than one place, or by the HTTP client itself. */
export const REFRESH_PATH = "/api/v1/auth/refresh";
export const CHANGE_EMAIL_PATH = "/api/v1/auth/me/email";
/** Tells an email change which session is ours, so only the others are ended. */
export const REFRESH_TOKEN_HEADER = "X-Refresh-Token";
