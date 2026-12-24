import { IAuthUser, Role } from "@/interface/IAuth";

export interface TokenClaims extends IAuthUser {
  expiresAt: number; // epoch ms
}

function decodePayload(token: string): Record<string, unknown> | null {
  const part = token.split(".")[1];
  if (!part) return null;
  try {
    const b64 = part.replace(/-/g, "+").replace(/_/g, "/").padEnd(Math.ceil(part.length / 4) * 4, "=");
    const json = decodeURIComponent(
      atob(b64)
        .split("")
        .map((c) => "%" + c.charCodeAt(0).toString(16).padStart(2, "0"))
        .join(""),
    );
    return JSON.parse(json);
  } catch {
    return null;
  }
}

/**
 * Reads the identity from a JWT for display and routing only. The signature is
 * verified by the backend on every request, never trusted here.
 */
export function parseToken(token: string): TokenClaims | null {
  const p = decodePayload(token);
  if (!p) return null;
  const { sub, employee_id, role, exp } = p;
  if (typeof sub !== "string" || typeof employee_id !== "string" || typeof exp !== "number") return null;
  if (role !== "employee" && role !== "admin") return null;
  return { userId: sub, employeeId: employee_id, role: role as Role, expiresAt: exp * 1000 };
}
