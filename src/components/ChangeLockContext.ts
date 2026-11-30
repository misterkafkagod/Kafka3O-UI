import { createContext, useContext } from "react";

export const productionReadOnlyNotice = "Production is read-only. Enable emergency mode to make changes.";

export type ChangeLock = {
  // True on a Production cluster without an active emergency mode: every control that changes Kafka is disabled.
  locked: boolean;
  notice: string;
};

// Outside a cluster page (and without a Console) nothing is locked; the server still decides every change.
export const ChangeLockContext = createContext<ChangeLock>({ locked: false, notice: productionReadOnlyNotice });

export function useChangeLock(): ChangeLock {
  return useContext(ChangeLockContext);
}
