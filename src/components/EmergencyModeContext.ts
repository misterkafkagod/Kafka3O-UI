import { createContext } from "react";
import type { EmergencyModeClient } from "../console/emergencyModeClient";

export type EmergencyModeAccess = {
  client: EmergencyModeClient;
  // How the session signed in; a local account confirms its password, a Cognito user signs in again at Cognito.
  authSource: "local" | "cognito";
};

// Undefined without a Console session: there is no emergency mode to enable.
export const EmergencyModeContext = createContext<EmergencyModeAccess | undefined>(undefined);
