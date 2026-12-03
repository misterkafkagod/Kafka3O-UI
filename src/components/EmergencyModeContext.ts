import { createContext } from "react";
import type { EmergencyModeClient } from "../console/emergencyModeClient";

// EmergencyConfirmation is a Cognito identity confirmation the browser has just returned from; result settles when the
// Console has decided whether emergency mode is on.
export type EmergencyConfirmation = {
  clusterId: string;
  result: Promise<void>;
};

export type EmergencyModeAccess = {
  client: EmergencyModeClient;
  // How the session signed in; a local account confirms its password, a Cognito user signs in again at Cognito.
  authSource: "local" | "cognito";
  // continueToCognito remembers the cluster page and sends the browser to the Cognito sign-in address.
  continueToCognito?: (clusterId: string, authorizationUrl: string) => void;
  confirmation?: EmergencyConfirmation;
};

// Undefined without a Console session: there is no emergency mode to enable.
export const EmergencyModeContext = createContext<EmergencyModeAccess | undefined>(undefined);
