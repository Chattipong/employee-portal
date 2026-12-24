/** Builds an unsigned JWT for tests (the client never verifies signatures). */
export function makeToken(over: Record<string, unknown> = {}, expInSeconds = 3600): string {
  const b64 = (o: unknown) => btoa(JSON.stringify(o)).replace(/=+$/, "").replace(/\+/g, "-").replace(/\//g, "_");
  const exp = Math.floor(Date.now() / 1000) + expInSeconds;
  return `${b64({ alg: "HS256", typ: "JWT" })}.${b64({
    sub: "c0000000-0000-0000-0000-000000000001",
    employee_id: "e0000000-0000-0000-0000-000000000001",
    role: "employee",
    exp,
    ...over,
  })}.sig`;
}
