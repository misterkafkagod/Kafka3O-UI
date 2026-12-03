import { useContext, useEffect, useId, useState, type FormEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { useQueryClient } from "@tanstack/react-query";
import type { GatewayEntry } from "../gateway/types";
import { EmergencyModeError, describeEmergencyModeError } from "../console/emergencyModeClient";
import { useNow } from "../hooks/useNow";
import { ChangeLockContext, productionReadOnlyNotice } from "./ChangeLockContext";
import { EmergencyModeContext, type EmergencyConfirmation } from "./EmergencyModeContext";
import { EnvironmentBannerSlot } from "./EnvironmentBannerSlot";
import styles from "./ClusterChangeAccess.module.css";

type ClusterChangeAccessProps = {
  gateway: GatewayEntry;
  children: ReactNode;
};

const adminOnlyNotice = "Only an ADMIN of this cluster can enable emergency mode.";
const cognitoNotice = "Signing in again with Cognito is not available.";

// Each Cognito confirmation the browser returned with is reported once per page load, not again on every visit.
const reportedConfirmations = new WeakSet<EmergencyConfirmation>();

// formatTimeLeft shows minutes and seconds, rounding down so zero is reached exactly when the server ends the mode.
export function formatTimeLeft(milliseconds: number): string {
  const seconds = Math.max(0, Math.floor(milliseconds / 1000));
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

// validEmergencyReason mirrors the Console's change-reason rules so a bad reason is caught before sending.
export function validEmergencyReason(reason: string): boolean {
  return reason !== "" && reason.trim() === reason && new TextEncoder().encode(reason).length <= 512 &&
    !/[\u0000-\u001f\u007f-\u009f]/.test(reason);
}

// ClusterChangeAccess shows a Production cluster's label and emergency mode, and locks every control that changes
// Kafka on Production until emergency mode is on (F72). The Console still refuses any change made without it.
export function ClusterChangeAccess({ gateway, children }: ClusterChangeAccessProps) {
  const access = useContext(EmergencyModeContext);
  const bannerSlot = useContext(EnvironmentBannerSlot);
  const queryClient = useQueryClient();
  const production = gateway.environment === "PRODUCTION";
  const expiresAt = gateway.emergency ? Date.parse(gateway.emergency.expiresAt) : Number.NaN;
  const now = useNow(production && Number.isFinite(expiresAt) ? 1000 : null);
  const active = production && Number.isFinite(expiresAt) && now < expiresAt;
  const [dialog, setDialog] = useState(false);
  const [ending, setEnding] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // When the time runs out the controls lock at once; the cluster list is then read again from the Console.
  const expired = production && Number.isFinite(expiresAt) && !active;
  useEffect(() => {
    if (expired) void queryClient.invalidateQueries({ queryKey: ["config"] });
  }, [expired, queryClient]);

  // Coming back from Cognito: the Console decides whether emergency mode is on, then the cluster list is read again.
  const confirmation = access?.confirmation?.clusterId === gateway.id ? access.confirmation : undefined;
  const [confirming, setConfirming] = useState(() => confirmation !== undefined && !reportedConfirmations.has(confirmation));
  useEffect(() => {
    if (!confirmation || reportedConfirmations.has(confirmation)) return;
    reportedConfirmations.add(confirmation);
    setConfirming(true);
    confirmation.result.then(
      () => setError(null),
      (caught: unknown) => setError(caught instanceof EmergencyModeError ? caught.message : describeEmergencyModeError("reauthentication_failed")),
    ).finally(() => {
      setConfirming(false);
      void queryClient.invalidateQueries({ queryKey: ["config"] });
    });
  }, [confirmation, queryClient]);

  const admin = gateway.effectiveRole === "ADMIN";
  const cognito = access?.authSource === "cognito";
  const canEnable = access !== undefined && admin && !confirming && (!cognito || access.continueToCognito !== undefined);
  const disabledReason = !admin ? adminOnlyNotice : cognito && access?.continueToCognito === undefined ? cognitoNotice : undefined;

  const end = async () => {
    if (!access || ending) return;
    setEnding(true);
    setError(null);
    try {
      await access.client.end(gateway.id);
    } catch (caught) {
      setError(caught instanceof EmergencyModeError ? caught.message : describeEmergencyModeError("unavailable"));
    } finally {
      setEnding(false);
      await queryClient.invalidateQueries({ queryKey: ["config"] });
    }
  };

  const banner = production && (
    <section aria-label={`${gateway.name} environment`} className={`${styles.banner} ${active ? styles.emergency : ""}`}>
      <div className={styles.status}>
        <span className={`${styles.label} ${active ? styles.emergencyLabel : ""}`}>
          {active ? "Production · Emergency mode" : "Production"}
        </span>
        {active ? (
          <>
            <span role="timer" aria-label="Emergency mode time left" className={styles.timer}>{formatTimeLeft(expiresAt - now)} left</span>
            <span className={styles.reason}>Reason: {gateway.emergency?.reason}</span>
            <button type="button" onClick={() => void end()} disabled={ending}>{ending ? "Ending…" : "End emergency mode"}</button>
          </>
        ) : (
          <>
            <span className={styles.notice}>{productionReadOnlyNotice}</span>
            {access !== undefined && (
              <button type="button" disabled={!canEnable || dialog} title={disabledReason}
                aria-describedby={disabledReason ? `${gateway.id}-emergency-unavailable` : undefined}
                onClick={() => { setError(null); setDialog(true); }}>
                Enable emergency mode
              </button>
            )}
            {access !== undefined && disabledReason && (
              <span id={`${gateway.id}-emergency-unavailable`} className={styles.notice}>{disabledReason}</span>
            )}
          </>
        )}
      </div>
      {confirming && <p role="status" className={styles.notice}>Confirming your identity with Cognito…</p>}
      {dialog && !active && access && (
        <EnableEmergencyMode gateway={gateway} onCancel={() => setDialog(false)} confirmWith={cognito && access.continueToCognito
          ? {
            kind: "cognito",
            start: async (reason) => access.continueToCognito?.(gateway.id, await access.client.startCognito(gateway.id, reason)),
          }
          : {
            kind: "password",
            enable: (reason, password) => access.client.enable(gateway.id, reason, password),
            onEnabled: async () => {
              setDialog(false);
              await queryClient.invalidateQueries({ queryKey: ["config"] });
            },
          }} />
      )}
      {error && <p role="alert" className={styles.error}>{error}</p>}
    </section>
  );

  // The banner sits right below the app header, as wide as it; without the app shell it stays above the page.
  return (
    <ChangeLockContext.Provider value={{ locked: production && !active, notice: productionReadOnlyNotice }}>
      {banner && bannerSlot ? createPortal(banner, bannerSlot) : banner}
      {children}
    </ChangeLockContext.Provider>
  );
}

type EnableEmergencyModeProps = {
  gateway: GatewayEntry;
  // A local account confirms its password here; a Cognito user is sent to Cognito to sign in again instead.
  confirmWith: { kind: "password"; enable: (reason: string, password: string) => Promise<void>; onEnabled: () => Promise<void> } |
    { kind: "cognito"; start: (reason: string) => Promise<void> };
  onCancel: () => void;
};

function EnableEmergencyMode({ gateway, confirmWith, onCancel }: EnableEmergencyModeProps) {
  const [reason, setReason] = useState("");
  const [password, setPassword] = useState("");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const reasonId = useId();
  const passwordId = useId();
  const cognito = confirmWith.kind === "cognito";

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (pending) return;
    if (!validEmergencyReason(reason)) {
      setError(describeEmergencyModeError("invalid_change_reason"));
      return;
    }
    if (!cognito && password === "") {
      setError("Enter your password to confirm it is you.");
      return;
    }
    setPending(true);
    setError(null);
    try {
      if (confirmWith.kind === "cognito") {
        // Stays pending: the page is leaving for Cognito.
        await confirmWith.start(reason);
        return;
      }
      await confirmWith.enable(reason, password);
      setPassword("");
      await confirmWith.onEnabled();
    } catch (caught) {
      setPassword("");
      setError(caught instanceof EmergencyModeError ? caught.message : describeEmergencyModeError("unavailable"));
      setPending(false);
    }
  };

  return (
    <form aria-label={`Enable emergency mode on ${gateway.name}`} className={styles.dialog} onSubmit={(event) => void submit(event)} noValidate>
      <p>
        For 30 minutes you can change {gateway.name}. Each change is audited with this reason.{" "}
        {cognito ? "You will sign in again at Cognito to confirm it is you." : "Enter your password to confirm it is you."}
      </p>
      <fieldset disabled={pending} className={styles.fields}>
        <label htmlFor={reasonId}>Reason</label>
        <textarea id={reasonId} value={reason} maxLength={512} rows={2} required onChange={(event) => setReason(event.target.value)} />
        {!cognito && (
          <>
            <label htmlFor={passwordId}>Password</label>
            <input id={passwordId} type="password" autoComplete="current-password" value={password} required
              onChange={(event) => setPassword(event.target.value)} />
          </>
        )}
        <div className={styles.actions}>
          <button type="submit">
            {cognito ? (pending ? "Opening Cognito…" : "Continue to Cognito") : (pending ? "Confirming…" : "Enable emergency mode")}
          </button>
          <button type="button" onClick={onCancel}>Cancel</button>
        </div>
      </fieldset>
      {error && <p role="alert" className={styles.error}>{error}</p>}
    </form>
  );
}
