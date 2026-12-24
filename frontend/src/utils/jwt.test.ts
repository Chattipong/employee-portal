import { parseToken } from "./jwt";
import { makeToken } from "@/test/token";

describe("parseToken", () => {
  it("reads identity and expiry", () => {
    const c = parseToken(makeToken({ role: "admin" }));
    expect(c).toMatchObject({ userId: "c0000000-0000-0000-0000-000000000001", role: "admin" });
    expect(c!.expiresAt).toBeGreaterThan(Date.now());
  });

  it.each(["", "abc", "a.b.c", "a.!!!.c"])("rejects garbage %j", (t) => {
    expect(parseToken(t)).toBeNull();
  });

  it("rejects an unknown role or missing claims", () => {
    expect(parseToken(makeToken({ role: "root" }))).toBeNull();
    expect(parseToken(makeToken({ employee_id: undefined }))).toBeNull();
    expect(parseToken(makeToken({ exp: "soon" }))).toBeNull();
  });
});
