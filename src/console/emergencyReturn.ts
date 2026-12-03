// Before leaving for Cognito to confirm their identity for emergency mode (F72-B3), the page remembers the cluster and
// the page to come back to. Cognito returns every sign-in to the same callback address, so this note is what tells an
// emergency confirmation apart from a sign-in. It lives in this tab's session storage only, and is used once.
export type EmergencyReturn = {
  clusterId: string;
  path: string;
};

const storageKey = "kafka3o.emergency.return";
// Matches the Console's Cognito attempt lifetime, with a little room for the page to load.
const maxAgeMs = 6 * 60 * 1000;

export function rememberEmergencyReturn(storage: Storage, value: EmergencyReturn, now = Date.now()): void {
  storage.setItem(storageKey, JSON.stringify({ ...value, savedAt: now }));
}

// takeEmergencyReturn removes the note and returns it when it is recent and well-formed.
export function takeEmergencyReturn(storage: Storage, now = Date.now()): EmergencyReturn | null {
  let raw: string | null;
  try {
    raw = storage.getItem(storageKey);
    storage.removeItem(storageKey);
  } catch {
    return null;
  }
  if (raw === null) return null;
  try {
    const value: unknown = JSON.parse(raw);
    if (typeof value !== "object" || value === null) return null;
    const { clusterId, path, savedAt } = value as Record<string, unknown>;
    if (typeof clusterId !== "string" || !/^[A-Za-z0-9._-]{1,128}$/.test(clusterId) ||
      typeof path !== "string" || !path.startsWith("/clusters/") || path.startsWith("//") || path.length > 2048 ||
      typeof savedAt !== "number" || now - savedAt < 0 || now - savedAt > maxAgeMs) {
      return null;
    }
    return { clusterId, path };
  } catch {
    return null;
  }
}
