import { describe, expect, it } from "vitest";
import { rememberEmergencyReturn, takeEmergencyReturn } from "./emergencyReturn";

function memoryStorage(): Storage {
  const values = new Map<string, string>();
  return {
    get length() { return values.size; },
    clear: () => values.clear(),
    getItem: (key) => values.get(key) ?? null,
    key: (index) => [...values.keys()][index] ?? null,
    removeItem: (key) => { values.delete(key); },
    setItem: (key, value) => { values.set(key, value); },
  };
}

describe("emergency return", () => {
  const now = Date.parse("2026-12-03T10:00:00Z");

  it("is taken once, within the Cognito attempt lifetime", () => {
    const storage = memoryStorage();
    rememberEmergencyReturn(storage, { clusterId: "kafka-b", path: "/clusters/kafka-b/topics?filter=a" }, now);
    expect(takeEmergencyReturn(storage, now + 60_000)).toEqual({ clusterId: "kafka-b", path: "/clusters/kafka-b/topics?filter=a" });
    expect(takeEmergencyReturn(storage, now + 60_000)).toBeNull();
    rememberEmergencyReturn(storage, { clusterId: "kafka-b", path: "/clusters/kafka-b" }, now);
    expect(takeEmergencyReturn(storage, now + 7 * 60_000)).toBeNull();
    expect(storage.length).toBe(0);
  });

  it("ignores a note that does not lead back to a cluster page", () => {
    for (const value of [
      { clusterId: "kafka-b", path: "https://evil.example/" }, { clusterId: "kafka-b", path: "//evil.example/clusters/x" },
      { clusterId: "kafka-b", path: "/administration" }, { clusterId: "../x", path: "/clusters/x" },
    ]) {
      const storage = memoryStorage();
      rememberEmergencyReturn(storage, value, now);
      expect(takeEmergencyReturn(storage, now), JSON.stringify(value)).toBeNull();
    }
    const storage = memoryStorage();
    storage.setItem("kafka3o.emergency.return", "not json");
    expect(takeEmergencyReturn(storage, now)).toBeNull();
  });
});
