import { useState, type ReactNode } from "react";
import { Link, useLocation, useMatch } from "react-router";
import type { LoadGatewayConfig } from "../config/loadGatewayConfig";
import { findGatewayById } from "../config/findGatewayById";
import type { GatewayCredentials } from "../gateway/GatewayCredentials";
import { useGatewayConfig } from "../hooks/useGatewayConfig";
import { AppearancePanel } from "../appearance/AppearancePanel";
import styles from "./AppShell.module.css";
import { GatewayCredentialsPanel } from "./GatewayCredentialsPanel";
import { EnvironmentBannerSlot } from "./EnvironmentBannerSlot";
import { GatewayConnectionContext } from "./GatewayConnectionContext";

type AppShellProps = {
  children: ReactNode;
  loadGatewayConfig: LoadGatewayConfig;
  credentials: GatewayCredentials;
  connectionOpen: boolean;
  selectedGatewayId?: string;
  onOpenConnection: () => void;
  onOpenGatewayConnection: (gatewayId: string) => void;
  onCloseConnection: () => void;
  // sessionIndicator is shown at the end of the header in the secured build.
  sessionIndicator?: ReactNode;
  // administrationLink shows the Administration page in the primary navigation.
  administrationLink?: boolean;
  // credentialsControl is false in the secured build, where the Console reaches every cluster.
  credentialsControl?: boolean;
};

type Breadcrumb = { label: string; to: string } | { label: string; current: true };

export function AppShell({ children, loadGatewayConfig, credentials, connectionOpen, selectedGatewayId, onOpenConnection, onOpenGatewayConnection, onCloseConnection, sessionIndicator, administrationLink, credentialsControl = true }: AppShellProps) {
  const location = useLocation();
  const [bannerSlot, setBannerSlot] = useState<HTMLDivElement | null>(null);
  const clusterMatch = useMatch({ path: "/clusters/:gatewayId", end: false });
  const topicMatch = useMatch({ path: "/clusters/:gatewayId/topics/:topicName", end: false });
  const topicsMatch = useMatch("/clusters/:gatewayId/topics");
  const brokersMatch = useMatch("/clusters/:gatewayId/brokers");
  const consumerGroupsMatch = useMatch("/clusters/:gatewayId/consumer-groups");
  const consumerGroupMatch = useMatch("/clusters/:gatewayId/consumer-groups/:groupId");
  const connectMatch = useMatch("/clusters/:gatewayId/connect");
  const metricsMatch = useMatch("/clusters/:gatewayId/metrics");
  const backupsMatch = useMatch("/clusters/:gatewayId/backups");
  const brokerConfigurationMatch = useMatch("/clusters/:gatewayId/configuration");
  const { data: gateways } = useGatewayConfig(loadGatewayConfig);
  const gateway = clusterMatch ? findGatewayById(gateways ?? [], clusterMatch.params.gatewayId) : undefined;
  const topicName = topicMatch?.params.topicName;
  const clusterPath = gateway ? `/clusters/${encodeURIComponent(gateway.id)}` : undefined;
  const gatewayBreadcrumb: Breadcrumb | undefined =
    gateway && clusterPath
      ? !topicName && !topicsMatch && !brokersMatch && !consumerGroupsMatch && !consumerGroupMatch && !brokerConfigurationMatch && !connectMatch && !backupsMatch && !metricsMatch
        ? { label: gateway.name, current: true }
        : { label: gateway.name, to: clusterPath }
      : undefined;
  const breadcrumbs: Breadcrumb[] = [];
  if (clusterMatch) {
    breadcrumbs.push({ label: "Clusters", to: "/" });
    if (gatewayBreadcrumb) breadcrumbs.push(gatewayBreadcrumb);
    if (topicName && clusterPath) {
      breadcrumbs.push({ label: "Topics", to: `${clusterPath}/topics` }, { label: topicName, current: true });
    } else if (topicsMatch) {
      breadcrumbs.push({ label: "Topics", current: true });
    } else if (brokersMatch) {
      breadcrumbs.push({ label: "Brokers", current: true });
    } else if (consumerGroupsMatch) {
      breadcrumbs.push({ label: "Consumer groups", current: true });
    } else if (consumerGroupMatch && clusterPath) {
      breadcrumbs.push({ label: "Consumer groups", to: `${clusterPath}/consumer-groups` }, { label: consumerGroupMatch.params.groupId ?? "", current: true });
    } else if (metricsMatch) {
      breadcrumbs.push({ label: "Metrics", current: true });
    } else if (connectMatch) {
      breadcrumbs.push({ label: "Kafka Connect", current: true });
    } else if (backupsMatch) {
      breadcrumbs.push({ label: "Backups", current: true });
    } else if (brokerConfigurationMatch) {
      breadcrumbs.push({ label: "Broker configuration", current: true });
    }
  }

  return (
    <div className={styles.shell}>
      <a className={styles.skipLink} href="#main-content">Skip to main content</a>
      <header>
        <h1>
          <Link to="/">Kafka3O</Link>
        </h1>
        <nav aria-label="Primary navigation">
          <Link
            to="/"
            aria-current={location.pathname === "/" ? "page" : clusterMatch ? "location" : undefined}
          >
            Clusters
          </Link>
          {administrationLink ? (
            <Link to="/administration" aria-current={location.pathname === "/administration" ? "page" : undefined}>
              Administration
            </Link>
          ) : null}
        </nav>
        <AppearancePanel />
        {credentialsControl ? (
          <GatewayCredentialsPanel
            loadGatewayConfig={loadGatewayConfig}
            credentials={credentials}
            open={connectionOpen}
            selectedGatewayId={selectedGatewayId}
            onOpen={onOpenConnection}
            onClose={onCloseConnection}
          />
        ) : null}
        {sessionIndicator}
      </header>
      {/* A Production cluster page shows its environment and emergency mode here, right below the header (F72). */}
      <div ref={setBannerSlot} className={styles.environmentBanner} />
      {breadcrumbs.length > 0 ? (
        <nav aria-label="Breadcrumb">
          <ol>
            {breadcrumbs.map((breadcrumb) => (
              <li key={breadcrumb.label}>
                {"current" in breadcrumb ? (
                  <span aria-current="page">{breadcrumb.label}</span>
                ) : (
                  <Link to={breadcrumb.to}>{breadcrumb.label}</Link>
                )}
              </li>
            ))}
          </ol>
        </nav>
      ) : null}
      <div id="main-content" className={styles.content} tabIndex={-1}>
        <EnvironmentBannerSlot.Provider value={bannerSlot}>
          <GatewayConnectionContext.Provider value={credentialsControl ? onOpenGatewayConnection : null}>
            {children}
          </GatewayConnectionContext.Provider>
        </EnvironmentBannerSlot.Provider>
      </div>
    </div>
  );
}
