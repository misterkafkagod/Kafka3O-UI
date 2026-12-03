import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { EmergencyModeError, type EmergencyModeClient } from "../console/emergencyModeClient";
import type { GatewayEntry } from "../gateway/types";
import { ClusterChangeAccess, formatTimeLeft, validEmergencyReason } from "./ClusterChangeAccess";
import { CreateTopic } from "./CreateTopic";
import { EmergencyModeContext, type EmergencyModeAccess } from "./EmergencyModeContext";
import { EnvironmentBannerSlot } from "./EnvironmentBannerSlot";

const prod: GatewayEntry = { id: "prod", name: "Prod", url: "https://c.example/api/clusters/prod/gateway", environment: "PRODUCTION",
  effectiveRole: "ADMIN", emergency: null };

function client(overrides: Partial<EmergencyModeClient> = {}): EmergencyModeClient {
  return {
    enable: vi.fn(async () => undefined), end: vi.fn(async () => undefined),
    startCognito: vi.fn(async () => "https://login.example/oauth2/authorize?prompt=login"), completeCognito: vi.fn(async () => undefined),
    ...overrides,
  };
}

function renderAccess(gateway: GatewayEntry, access: EmergencyModeAccess | undefined, queryClient = new QueryClient()) {
  return render(
    <QueryClientProvider client={queryClient}>
      <EmergencyModeContext.Provider value={access}>
        <ClusterChangeAccess gateway={gateway}>
          <CreateTopic gateway={gateway} createTopic={vi.fn()} />
        </ClusterChangeAccess>
      </EmergencyModeContext.Provider>
    </QueryClientProvider>,
  );
}

const createButton = () => screen.getByRole("button", { name: "Create topic" });

afterEach(() => {
  vi.useRealTimers();
});

describe("ClusterChangeAccess", () => {
  it("leaves Non-production clusters and builds without a Console unlocked and unlabeled", () => {
    renderAccess({ ...prod, environment: "NON_PRODUCTION" }, { client: client(), authSource: "local" });
    expect(screen.queryByRole("region", { name: "Prod environment" })).toBeNull();
    expect(createButton().matches(":disabled")).toBe(false);
  });

  it("locks Production changes and enables emergency mode with a reason and the password", async () => {
    const user = userEvent.setup();
    const api = client();
    const queryClient = new QueryClient();
    const invalidate = vi.spyOn(queryClient, "invalidateQueries");
    renderAccess(prod, { client: api, authSource: "local" }, queryClient);
    const banner = screen.getByRole("region", { name: "Prod environment" });
    expect(banner.textContent).toContain("Production");
    expect(banner.textContent).toContain("Production is read-only. Enable emergency mode to make changes.");
    expect(createButton().matches(":disabled")).toBe(true);

    await user.click(screen.getByRole("button", { name: "Enable emergency mode" }));
    const form = screen.getByRole("form", { name: "Enable emergency mode on Prod" });
    expect(form.textContent).toContain("For 30 minutes");
    await user.click(screen.getAllByRole("button", { name: "Enable emergency mode" }).at(-1)!);
    expect(screen.getByRole("alert").textContent).toContain("Enter a reason");
    await user.type(screen.getByLabelText("Reason"), " padded");
    await user.type(screen.getByLabelText("Password"), "secret");
    await user.click(screen.getAllByRole("button", { name: "Enable emergency mode" }).at(-1)!);
    expect(screen.getByRole("alert").textContent).toContain("Enter a reason");
    expect(api.enable).not.toHaveBeenCalled();

    await user.clear(screen.getByLabelText("Reason"));
    await user.type(screen.getByLabelText("Reason"), "Broker disk full");
    await user.click(screen.getAllByRole("button", { name: "Enable emergency mode" }).at(-1)!);
    expect(api.enable).toHaveBeenCalledWith("prod", "Broker disk full", "secret");
    await waitFor(() => expect(screen.queryByRole("form", { name: "Enable emergency mode on Prod" })).toBeNull());
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["config"] });
  });

  it("keeps the dialog open and clears the password when it is wrong", async () => {
    const user = userEvent.setup();
    const api = client({ enable: vi.fn(async () => { throw new EmergencyModeError("authentication_failed"); }) });
    renderAccess(prod, { client: api, authSource: "local" });
    await user.click(screen.getByRole("button", { name: "Enable emergency mode" }));
    await user.type(screen.getByLabelText("Reason"), "Broker disk full");
    await user.type(screen.getByLabelText("Password"), "wrong");
    await user.click(screen.getAllByRole("button", { name: "Enable emergency mode" }).at(-1)!);
    expect((await screen.findByRole("alert")).textContent).toBe("The password is incorrect.");
    expect((screen.getByLabelText("Password") as HTMLInputElement).value).toBe("");
    expect(screen.getByRole("form", { name: "Enable emergency mode on Prod" })).toBeTruthy();
    expect(createButton().matches(":disabled")).toBe(true);
  });

  it("shows the emergency label, reason and time left, unlocks changes, and locks again at zero", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: false });
    vi.setSystemTime(new Date("2026-11-29T10:00:00.000Z"));
    const queryClient = new QueryClient();
    const invalidate = vi.spyOn(queryClient, "invalidateQueries");
    renderAccess({ ...prod, emergency: { reason: "Broker disk full", expiresAt: "2026-11-29T10:00:02.000Z" } },
      { client: client(), authSource: "local" }, queryClient);
    const banner = screen.getByRole("region", { name: "Prod environment" });
    expect(banner.textContent).toContain("Production · Emergency mode");
    expect(banner.textContent).toContain("Reason: Broker disk full");
    expect(screen.getByRole("timer", { name: "Emergency mode time left" }).textContent).toBe("0:02 left");
    expect(createButton().matches(":disabled")).toBe(false);
    act(() => { vi.advanceTimersByTime(1000); });
    expect(screen.getByRole("timer").textContent).toBe("0:01 left");
    act(() => { vi.advanceTimersByTime(1000); });
    expect(banner.textContent).not.toContain("Emergency mode ·");
    expect(screen.queryByRole("timer")).toBeNull();
    expect(createButton().matches(":disabled")).toBe(true);
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["config"] });
  });

  it("ends emergency mode on the server", async () => {
    const user = userEvent.setup();
    const api = client();
    renderAccess({ ...prod, emergency: { reason: "Broker disk full", expiresAt: new Date(Date.now() + 60_000).toISOString() } },
      { client: api, authSource: "local" });
    await user.click(screen.getByRole("button", { name: "End emergency mode" }));
    expect(api.end).toHaveBeenCalledWith("prod");
  });

  it("shows the banner in the slot below the app header while the lock still covers the page", () => {
    const slot = document.body.appendChild(document.createElement("div"));
    render(
      <QueryClientProvider client={new QueryClient()}>
        <EnvironmentBannerSlot.Provider value={slot}>
          <EmergencyModeContext.Provider value={{ client: client(), authSource: "local" }}>
            <div data-testid="page">
              <ClusterChangeAccess gateway={prod}>
                <CreateTopic gateway={prod} createTopic={vi.fn()} />
              </ClusterChangeAccess>
            </div>
          </EmergencyModeContext.Provider>
        </EnvironmentBannerSlot.Provider>
      </QueryClientProvider>,
    );
    const banner = screen.getByRole("region", { name: "Prod environment" });
    expect(banner.parentElement).toBe(slot);
    expect(screen.getByTestId("page").contains(banner)).toBe(false);
    expect(createButton().matches(":disabled")).toBe(true);
    slot.remove();
  });

  it("lets only an ADMIN enable it", () => {
    const { unmount } = renderAccess({ ...prod, effectiveRole: "VIEWER" }, { client: client(), authSource: "local" });
    const viewerButton = screen.getByRole("button", { name: "Enable emergency mode" });
    expect(viewerButton.matches(":disabled")).toBe(true);
    expect(screen.getByRole("region", { name: "Prod environment" }).textContent).toContain("Only an ADMIN of this cluster can enable emergency mode.");
    unmount();
    renderAccess(prod, { client: client(), authSource: "cognito" });
    expect(screen.getByRole("button", { name: "Enable emergency mode" }).matches(":disabled")).toBe(true);
    expect(screen.getByRole("region", { name: "Prod environment" }).textContent).toContain("Signing in again with Cognito is not available.");
  });

  it("sends a Cognito ADMIN to Cognito with the reason and no password", async () => {
    const user = userEvent.setup();
    const api = client();
    const continueToCognito = vi.fn();
    renderAccess(prod, { client: api, authSource: "cognito", continueToCognito });
    await user.click(screen.getByRole("button", { name: "Enable emergency mode" }));
    const form = screen.getByRole("form", { name: "Enable emergency mode on Prod" });
    expect(form.textContent).toContain("You will sign in again at Cognito to confirm it is you.");
    expect(screen.queryByLabelText("Password")).toBeNull();
    await user.type(screen.getByLabelText("Reason"), "Broker disk full");
    await user.click(screen.getByRole("button", { name: "Continue to Cognito" }));
    expect(api.startCognito).toHaveBeenCalledWith("prod", "Broker disk full");
    expect(continueToCognito).toHaveBeenCalledWith("prod", "https://login.example/oauth2/authorize?prompt=login");
    expect(screen.getByRole("button", { name: "Opening Cognito…" }).matches(":disabled")).toBe(true);
  });

  it("shows why Cognito could not be started", async () => {
    const user = userEvent.setup();
    const api = client({ startCognito: vi.fn(async () => { throw new EmergencyModeError("sso_unavailable"); }) });
    const continueToCognito = vi.fn();
    renderAccess(prod, { client: api, authSource: "cognito", continueToCognito });
    await user.click(screen.getByRole("button", { name: "Enable emergency mode" }));
    await user.type(screen.getByLabelText("Reason"), "Broker disk full");
    await user.click(screen.getByRole("button", { name: "Continue to Cognito" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Cognito sign-in is unavailable. Try again later.");
    expect(continueToCognito).not.toHaveBeenCalled();
  });

  it("reports the outcome of coming back from Cognito once, on that cluster only", async () => {
    let fail: (error: unknown) => void = () => undefined;
    const result = new Promise<void>((_, reject) => { fail = reject; });
    result.catch(() => undefined);
    const confirmation = { clusterId: "prod", result };
    const queryClient = new QueryClient();
    const invalidate = vi.spyOn(queryClient, "invalidateQueries");
    const access = { client: client(), authSource: "cognito" as const, continueToCognito: vi.fn(), confirmation };
    const { unmount } = renderAccess(prod, access, queryClient);
    expect(screen.getByRole("status").textContent).toBe("Confirming your identity with Cognito…");
    expect(screen.getByRole("button", { name: "Enable emergency mode" }).matches(":disabled")).toBe(true);
    await act(async () => { fail(new EmergencyModeError("reauthentication_failed")); });
    expect((await screen.findByRole("alert")).textContent).toBe("Identity could not be confirmed again; emergency mode is off.");
    expect(screen.queryByRole("status")).toBeNull();
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["config"] });
    unmount();
    renderAccess(prod, access);
    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("does not report another cluster's Cognito confirmation", () => {
    renderAccess(prod, { client: client(), authSource: "cognito", continueToCognito: vi.fn(),
      confirmation: { clusterId: "other", result: new Promise<void>(() => undefined) } });
    expect(screen.queryByRole("status")).toBeNull();
    expect(screen.getByRole("button", { name: "Enable emergency mode" }).matches(":disabled")).toBe(false);
  });
});

describe("emergency mode helpers", () => {
  it("formats the time left and checks reasons like the Console", () => {
    expect(formatTimeLeft(30 * 60 * 1000)).toBe("30:00");
    expect(formatTimeLeft(29 * 60 * 1000 + 59_999)).toBe("29:59");
    expect(formatTimeLeft(-5)).toBe("0:00");
    expect(validEmergencyReason("Broker disk full")).toBe(true);
    expect(validEmergencyReason("é".repeat(256))).toBe(true);
    for (const reason of ["", " lead", "trail ", "a\nb", "a".repeat(513)]) expect(validEmergencyReason(reason)).toBe(false);
  });
});
