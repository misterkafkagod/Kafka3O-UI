import { describe, expect, it } from "vitest";
import { parseConsoleSession } from "./parseConsoleSession";

describe("parseConsoleSession", () => {
  const session = {
    accountId: "account-1",
    username: "admin",
    mustChangePassword: false,
    absoluteExpiresAt: "2026-11-06T12:34:56Z",
  };

  it("returns only the expected session fields", () => {
    expect(parseConsoleSession({ ...session, passwordHash: "must-not-escape" })).toEqual(session);
  });

  it("keeps the authentication source, which decides how emergency mode confirms identity", () => {
    expect(parseConsoleSession(session)).toEqual(session);
    expect(parseConsoleSession({ ...session, authSource: "local" })).toEqual({ ...session, authSource: "local" });
    expect(parseConsoleSession({ ...session, username: "cognito-user", authSource: "cognito" })).toEqual({
      ...session,
      username: "cognito-user",
      authSource: "cognito",
    });
    expect(() => parseConsoleSession({ ...session, authSource: "saml" })).toThrow();
  });

  it("keeps only the administration flags when the session check reports them", () => {
    expect(parseConsoleSession({ ...session, administration: { access: false, audit: true, extra: true } })).toEqual({
      ...session,
      administration: { access: false, audit: true },
    });
    expect(parseConsoleSession(session).administration).toBeUndefined();
  });

  it("rejects malformed administration flags", () => {
    for (const administration of [null, true, [], {}, { access: true }, { access: "true", audit: false }, { access: true, audit: 1 }]) {
      expect(() => parseConsoleSession({ ...session, administration }), JSON.stringify(administration)).toThrow(expect.objectContaining({ code: "invalid_response" }));
    }
  });

  it("rejects malformed or unnormalized server results", () => {
    for (const value of [
      null, [], {}, { ...session, accountId: "" }, { ...session, accountId: " id" },
      { ...session, accountId: "id\u0000" }, { ...session, username: "Admin" },
      { ...session, username: "bad name" }, { ...session, mustChangePassword: "false" },
      { ...session, absoluteExpiresAt: "tomorrow" },
      { ...session, absoluteExpiresAt: "2026-02-31T12:34:56Z" },
      { ...session, absoluteExpiresAt: "2026-11-06T12:34:56+00:00" },
    ]) {
      expect(() => parseConsoleSession(value)).toThrowError(expect.objectContaining({ code: "invalid_response" }));
    }
  });
});
