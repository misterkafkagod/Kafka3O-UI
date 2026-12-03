import { describe, expect, it, vi } from "vitest";
import { createEmergencyModeClient, EmergencyModeError } from "./emergencyModeClient";

const origin = "https://console.example";
const csrf = "A".repeat(42) + "E";
const cookies = () => `__Host-kafka3o_csrf=${csrf}`;

function respond(status: number, body?: unknown) {
  return vi.fn(async (_url: RequestInfo | URL, _init?: RequestInit) =>
    new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));
}

describe("emergency mode client: Cognito confirmation", () => {
  it("starts with the reason and returns the Cognito address", async () => {
    const fetchFn = respond(200, { authorizationUrl: "https://login.example/oauth2/authorize?prompt=login" });
    const client = createEmergencyModeClient(fetchFn, origin, cookies, vi.fn());
    await expect(client.startCognito("kafka-b", "Broker disk full")).resolves.toBe("https://login.example/oauth2/authorize?prompt=login");
    const [url, init] = fetchFn.mock.calls[0];
    expect(url).toBe(`${origin}/api/clusters/kafka-b/emergency/cognito/start`);
    expect(init?.method).toBe("POST");
    expect(JSON.parse(String(init?.body))).toEqual({ reason: "Broker disk full" });
    expect(new Headers(init?.headers).get("X-Kafka3O-CSRF")).toBe(csrf);
  });

  it("refuses an address that is not HTTPS", async () => {
    const client = createEmergencyModeClient(respond(200, { authorizationUrl: "javascript:alert(1)" }), origin, cookies, vi.fn());
    await expect(client.startCognito("kafka-b", "Broker disk full")).rejects.toMatchObject({ code: "unavailable" });
  });

  it("reports why it could not start", async () => {
    for (const [code, expected] of [["sign_in_throttled", "authentication_throttled"], ["sso_unavailable", "sso_unavailable"],
      ["production_admin_required", "production_admin_required"], ["something_new", "unavailable"]]) {
      const client = createEmergencyModeClient(respond(code === "sso_unavailable" ? 503 : 403, { code }), origin, cookies, vi.fn());
      await expect(client.startCognito("kafka-b", "reason"), code).rejects.toMatchObject({ code: expected });
    }
  });

  it("completes with the callback query and reports a failed confirmation", async () => {
    const fetchFn = respond(201, { clusterId: "kafka-b", reason: "Broker disk full", expiresAt: "2026-12-03T10:30:00.000Z" });
    const client = createEmergencyModeClient(fetchFn, origin, cookies, vi.fn());
    await expect(client.completeCognito("kafka-b", "?code=abc&state=xyz")).resolves.toBeUndefined();
    const [url, init] = fetchFn.mock.calls[0];
    expect(url).toBe(`${origin}/api/clusters/kafka-b/emergency/cognito/callback`);
    expect(JSON.parse(String(init?.body))).toEqual({ query: "code=abc&state=xyz" });

    const failing = createEmergencyModeClient(respond(403, { code: "reauthentication_failed" }), origin, cookies, vi.fn());
    const failure = await failing.completeCognito("kafka-b", "?code=abc&state=xyz").catch((error: unknown) => error);
    expect(failure).toBeInstanceOf(EmergencyModeError);
    expect((failure as EmergencyModeError).message).toBe("Identity could not be confirmed again; emergency mode is off.");
    await expect(failing.completeCognito("kafka-b", "")).rejects.toMatchObject({ code: "reauthentication_failed" });
  });

  it("treats 401 as the end of the session", async () => {
    const ended = vi.fn();
    const client = createEmergencyModeClient(respond(401, { code: "unauthorized" }), origin, cookies, ended);
    await expect(client.completeCognito("kafka-b", "?code=abc&state=xyz")).rejects.toBeInstanceOf(EmergencyModeError);
    expect(ended).toHaveBeenCalledOnce();
  });
});
