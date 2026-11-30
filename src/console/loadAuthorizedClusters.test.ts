import { describe, expect, it, vi } from "vitest";
import { loadAuthorizedClusters } from "./loadAuthorizedClusters";

describe("loadAuthorizedClusters", () => {
  it("maps authorized clusters to same-origin forwarding bases", async () => {
    const fetchFn = vi.fn<typeof fetch>(async () => Response.json({ clusters: [
      { id: "dev", name: "Dev", environment: "NON_PRODUCTION", effectiveRole: "OPERATOR", emergency: null },
    ] }));
    await expect(loadAuthorizedClusters(fetchFn, "https://console.example", () => {})).resolves.toEqual([
      { id: "dev", name: "Dev", url: "https://console.example/api/clusters/dev/gateway", environment: "NON_PRODUCTION", effectiveRole: "OPERATOR", emergency: null },
    ]);
    expect(fetchFn.mock.calls[0][1]?.credentials).toBe("same-origin");
  });

  it("carries the session's active emergency mode on a cluster", async () => {
    const fetchFn = vi.fn<typeof fetch>(async () => Response.json({ clusters: [
      { id: "prod", name: "Prod", environment: "PRODUCTION", effectiveRole: "ADMIN",
        emergency: { clusterId: "prod", reason: "Broker disk full", expiresAt: "2026-11-29T10:30:00.000Z" } },
    ] }));
    await expect(loadAuthorizedClusters(fetchFn, "https://c.example", () => {})).resolves.toEqual([
      { id: "prod", name: "Prod", url: "https://c.example/api/clusters/prod/gateway", environment: "PRODUCTION", effectiveRole: "ADMIN",
        emergency: { reason: "Broker disk full", expiresAt: "2026-11-29T10:30:00.000Z" } },
    ]);
  });

  it("ends the session on 401 and rejects malformed or path-like cluster IDs, roles and emergency modes", async () => {
    const onUnauthorized = vi.fn();
    await expect(loadAuthorizedClusters(async () => new Response(null, { status: 401 }), "https://c.example", onUnauthorized)).rejects.toThrow();
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
    const valid = { name: "x", environment: "", effectiveRole: "VIEWER", emergency: null };
    for (const clusters of [
      [{ ...valid, id: "../admin" }], [{ ...valid, id: "a/b" }], [{ ...valid, id: ".." }], [{ ...valid, id: "dev", environment: "STAGING" }],
      [{ ...valid, id: "dev", effectiveRole: "ROOT" }], [{ ...valid, id: "dev", effectiveRole: undefined }],
      [{ ...valid, id: "dev", emergency: { clusterId: "other", reason: "r", expiresAt: "2026-11-29T10:30:00Z" } }],
      [{ ...valid, id: "dev", emergency: { clusterId: "dev", reason: "", expiresAt: "2026-11-29T10:30:00Z" } }],
      [{ ...valid, id: "dev", emergency: { clusterId: "dev", reason: "r", expiresAt: "soon" } }],
      "nope",
    ]) {
      await expect(loadAuthorizedClusters(async () => Response.json({ clusters }), "https://c.example", () => {})).rejects.toThrow("invalid");
    }
  });
});
