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
  | "reauthentication_failed"
  | "sso_unavailable"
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
  // Starts confirming a Cognito user again (F72-B3) and returns the Cognito sign-in address to send the browser to.
  startCognito(clusterId: string, reason: string): Promise<string>;
  // Finishes it with the query Cognito returned; emergency mode is on when this resolves.
  completeCognito(clusterId: string, query: string): Promise<void>;
};

const knownCodes: ReadonlySet<string> = new Set<EmergencyModeErrorCode>([
  "authentication_failed", "authentication_throttled", "invalid_change_reason", "production_admin_required",
  "emergency_mode_active", "not_production", "cognito_reauthentication_required", "reauthentication_failed", "sso_unavailable",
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
    case "reauthentication_failed":
      return "Identity could not be confirmed again; emergency mode is off.";
    case "sso_unavailable":
      return "Cognito sign-in is unavailable. Try again later.";
    case "unavailable":
      return "Emergency mode is unavailable. Try again.";
  }
}

function errorCode(code: string | undefined): EmergencyModeErrorCode {
  if (code === "sign_in_throttled") return "authentication_throttled";
  return code !== undefined && knownCodes.has(code) ? code as EmergencyModeErrorCode : "unavailable";
}

// createEmergencyModeClient talks to the Console's same-origin emergency mode routes. A 401 means the Console
// session ended; a wrong password or a failed Cognito confirmation is 403, so it never signs the user out.
export function createEmergencyModeClient(fetchFn: typeof fetch, origin: string, readCookies: () => string,
  onUnauthorized: () => void): EmergencyModeClient {
  const send = async (method: "POST" | "DELETE", clusterId: string, route: "" | "/cognito/start" | "/cognito/callback", body?: string) => {
    if (!/^[A-Za-z0-9._-]{1,128}$/.test(clusterId) || clusterId === "." || clusterId === "..") {
      throw new EmergencyModeError("unavailable");
    }
    const headers = new Headers({ Accept: "application/json", "X-Kafka3O-CSRF": readConsoleCsrf(readCookies()) });
    if (body !== undefined) headers.set("Content-Type", "application/json");
    let response: Response;
    try {
      response = await fetchFn(`${origin}/api/clusters/${clusterId}/emergency${route}`, {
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
    let json: unknown;
    try {
      json = await response.json();
      code = !response.ok && isRecord(json) && typeof json.code === "string" ? json.code : undefined;
    } catch {
      json = undefined;
    }
    return { status: response.status, code, json };
  };
  return {
    async enable(clusterId, reason, password) {
      const { status, code } = await send("POST", clusterId, "", JSON.stringify({ reason, password }));
      if (status === 201) return;
      throw new EmergencyModeError(errorCode(code));
    },
    async end(clusterId) {
      const { status, code } = await send("DELETE", clusterId, "");
      if (status === 204 || (status === 404 && code === "emergency_mode_inactive")) return;
      throw new EmergencyModeError("unavailable");
    },
    async startCognito(clusterId, reason) {
      const { status, code, json } = await send("POST", clusterId, "/cognito/start", JSON.stringify({ reason }));
      if (status !== 200) throw new EmergencyModeError(errorCode(code));
      const url = isRecord(json) && typeof json.authorizationUrl === "string" ? json.authorizationUrl : "";
      try {
        if (new URL(url).protocol === "https:") return url;
      } catch {
        // An unparsable address is reported below.
      }
      throw new EmergencyModeError("unavailable");
    },
    async completeCognito(clusterId, query) {
      const raw = query.startsWith("?") ? query.slice(1) : query;
      if (raw.length === 0 || raw.length > 8192) throw new EmergencyModeError("reauthentication_failed");
      const { status, code } = await send("POST", clusterId, "/cognito/callback", JSON.stringify({ query: raw }));
      if (status === 201) return;
      throw new EmergencyModeError(errorCode(code));
    },
  };
}
