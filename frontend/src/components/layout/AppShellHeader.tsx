import { SearchOutlined } from "@ant-design/icons";
import { Input, Space, Tag, Typography } from "antd";

import { GlobalContextSwitcher } from "./GlobalContextSwitcher";
import { useAppContextStore } from "../../store/app-context";

const { Title, Text } = Typography;

export function AppShellHeader() {
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const activeClusterLabel = useAppContextStore((state) => state.activeClusterName);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);

  return (
    <div className="app-shell-header">
      <div>
        <Title level={4} style={{ margin: 0, color: "#0f172a" }}>
          K8s ManyClusterManager
        </Title>
        <Space size={8} wrap>
          <Text type="secondary">
            Focused multi-cluster Kubernetes operations for the MVP scope.
          </Text>
          {activeClusterLabel ? <Tag color="blue">{activeClusterLabel}</Tag> : null}
          {activeNamespace ? <Tag color="geekblue">{activeNamespace}</Tag> : null}
        </Space>
      </div>
      <Space size={12} wrap align="start">
        <Input
          allowClear
          prefix={<SearchOutlined />}
          placeholder="Search current view"
          style={{ width: 240 }}
          value={searchTerm}
          onChange={(event) => setSearchTerm(event.target.value)}
        />
        <GlobalContextSwitcher />
      </Space>
    </div>
  );
}
