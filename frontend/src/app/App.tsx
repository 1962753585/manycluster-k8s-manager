import { App as AntApp, ConfigProvider, Layout, theme } from "antd";
import { useEffect } from "react";

import { AppRouter } from "../router";
import { AppShellHeader } from "../components/layout/AppShellHeader";
import { AppShellSidebar } from "../components/layout/AppShellSidebar";
import { AppLoadingBar } from "../components/feedback/AppLoadingBar";
import { OperationResultDrawer } from "../components/feedback/OperationResultDrawer";
import { OperationToastHost } from "../features/platform/components/OperationToastHost";
import { useContextRefresh } from "../hooks/useContextRefresh";
import { clusterService } from "../services/cluster-service";
import { namespaceService } from "../services/namespace-service";
import { useAppContextStore } from "../store/app-context";

const { Sider, Header, Content } = Layout;

export function App() {
  useContextRefresh();
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const setCluster = useAppContextStore((state) => state.setCluster);
  const replaceContextOptions = useAppContextStore((state) => state.replaceContextOptions);

  useEffect(() => {
    void clusterService.listClusters().then((clusters) => {
      const clusterOptions = clusters.map((cluster) => ({
        label: cluster.alias,
        value: cluster.id,
        disabled: cluster.status === "disabled"
      }));

      replaceContextOptions(clusterOptions, []);
      if (!activeClusterId && clusterOptions.length > 0) {
        setCluster(clusterOptions[0].value, clusterOptions[0].label);
      }
    });
  }, [activeClusterId, replaceContextOptions, setCluster]);

  useEffect(() => {
    if (!activeClusterId) {
      replaceContextOptions(useAppContextStore.getState().clusterOptions, []);
      return;
    }

    void namespaceService.listNamespaces(activeClusterId).then((namespaces) => {
      replaceContextOptions(
        useAppContextStore.getState().clusterOptions,
        namespaces.map((namespace) => ({
          label: namespace.name,
          value: namespace.name
        }))
      );
    });
  }, [activeClusterId, replaceContextOptions]);

  return (
    <ConfigProvider
      theme={{
        algorithm: theme.defaultAlgorithm,
        token: {
          colorPrimary: "#1565c0",
          borderRadius: 12,
          colorBgLayout: "#eef3f7",
          fontFamily: '"Segoe UI", "PingFang SC", sans-serif'
        }
      }}
    >
      <AntApp>
        <Layout style={{ minHeight: "100vh" }}>
          <Sider
            breakpoint="lg"
            collapsedWidth={72}
            width={244}
            style={{
              background:
                "linear-gradient(180deg, rgba(8,25,52,1) 0%, rgba(13,42,78,1) 100%)",
              boxShadow: "8px 0 24px rgba(8, 25, 52, 0.08)"
            }}
          >
            <AppShellSidebar />
          </Sider>
          <Layout>
            <Header
              style={{
                height: "auto",
                padding: 0,
                background: "transparent"
              }}
            >
              <AppShellHeader />
            </Header>
            <AppLoadingBar />
            <Content style={{ padding: 24 }}>
              <AppRouter />
            </Content>
          </Layout>
          <OperationToastHost />
          <OperationResultDrawer />
        </Layout>
      </AntApp>
    </ConfigProvider>
  );
}
