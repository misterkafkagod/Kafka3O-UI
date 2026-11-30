import { isRecord } from "../gateway/isRecord";
import { readConsoleCsrf } from "./readConsoleCsrf";

export type EmergencyModeErrorCode =
  | "authentication_failed"
  | "authentication_throttled"
  | "invalid_change_reason"
  | "production_admin_required"
  | "emergency_mode_active"
  | "not_production"
  | "cognito_reauthentication_required"
  | "unavailable";

export class EmergencyModeError extends Error {
  constructor(readonly code: EmergencyModeErrorCode) {
    super(describeEmergencyModeError(code));
    this.name = "EmergencyModeError";
  }
}

export type EmergencyModeClient = {
  // Enables emergency mode on a Production cluster after the server checks the password again.
  enable(clusterId: string, reason: string, password: string): Promise<void>;
  // Ends the session's emergency mode on the cluster; ending a mode that already ended succeeds.
  end(clusterId: string): Promise<void>;
};

const knownCodes: ReadonlySet<string> = new Set<EmergencyModeErrorCode>([
  "authentication_failed", "authentication_throttled", "invalid_change_reason", "production_admin_required",
  "emergency_mode_active", "not_production", "cognito_reauthentication_required",
]);

export function describeEmergencyModeError(code: EmergencyModeErrorCode): string {
  switch (code) {
    case "authentication_failed":
      return "The password is incorrect.";
    case "authentication_throttled":
      return "Too many attempts. Try again in 15 minutes.";
    case "invalid_change_reason":
      return "Enter a reason of up to 512 characters, without leading or trailing spaces.";
    case "production_admin_required":
      return "Only an ADMIN of this cluster can enable emergency mode.";
    case "emergency_mode_active":
      return "Emergency mode is already on for this cluster.";
    case "not_production":
      return "Emergency mode applies only to Production clusters.";
    case "cognito_reauthentication_required":
      return "Confirm your identity with Cognito to enable emergency mode.";
    case "unavailable":
      return "Emergency mode is unavailable. Try again.";
  }
}

// createEmergencyModeClient talks to the Console's same-origin emergency mode routes. A 401 means the Console
// session ended; a wrong password is 403, so it never signs the user out.
export function createEmergencyModeClient(fetchFn: typeof fetch, origin: string, readCookies: () => string,
  onUnauthorized: () => void): EmergencyModeClient {
  const send = async (method: "POST" | "DELETE", clusterId: string, body?: string) => {
    if (!/^[A-Za-z0-9._-]{1,128}$/.test(clusterId) || clusterId === "." || clusterId === "..") {
      throw new EmergencyModeError("unavailable");
    }
    const headers = new Headers({ Accept: "application/json", "X-Kafka3O-CSRF": readConsoleCsrf(readCookies()) });
    if (body !== undefined) headers.set("Content-Type", "application/json");
    let response: Response;
    try {
      response = await fetchFn(`${origin}/api/clusters/${clusterId}/emergency`, {
        method, body, headers, credentials: "same-origin", mode: "same-origin", redirect: "error", cache: "no-store",
        referrerPolicy: "no-referrer", signal: AbortSignal.timeout(20000),
      });
    } catch {
      throw new EmergencyModeError("unavailable");
    }
    if (response.status === 401) {
      onUnauthorized();
      throw new EmergencyModeError("unavailable");
    }
    let code: string | undefined;
    if (!response.ok) {
      try {
        const problem: unknown = await response.json();
        code = isRecord(problem) && typeof problem.code === "string" ? problem.code : undefined;
      } catch {
        code = undefined;
      }
    }
    return { status: response.status, code };
  };
  return {
    async enable(clusterId, reason, password) {
      const { status, code } = await send("POST", clusterId, JSON.stringify({ reason, password }));
      if (status === 201) return;
      throw new EmergencyModeError(code !== undefined && knownCodes.has(code) ? code as EmergencyModeErrorCode : "unavailable");
    },
    async end(clusterId) {
      const { status, code } = await send("DELETE", clusterId);
      if (status === 204 || (status === 404 && code === "emergency_mode_inactive")) return;
      throw new EmergencyModeError("unavailable");
    },
  };
}
