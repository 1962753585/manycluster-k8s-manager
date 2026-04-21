import { useEffect, useState } from "react";
import { Button, Card, Col, Row, Space, Table, Tag, Typography } from "antd";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { resourceService, type ConfigResource, type PVCResource, type ServiceResource } from "../../../services/resource-service";
import { useAppContextStore } from "../../../store/app-context";

export function ResourcesPage() {
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const [services, setServices] = useState<ServiceResource[]>([]);
  const [configs, setConfigs] = useState<ConfigResource[]>([]);
  const [pvcs, setPvcs] = useState<PVCResource[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();

  useEffect(() => {
    void loadResources();
  }, [activeClusterId, activeNamespace]);

  async function loadResources() {
    setLoading(true);
    await Promise.all([
      resourceService.listServices(activeClusterId, activeNamespace),
      resourceService.listConfigs(activeClusterId, activeNamespace),
      resourceService.listPVCs(activeClusterId, activeNamespace)
    ])
      .then(([nextServices, nextConfigs, nextPvcs]) => {
        setServices(nextServices);
        setConfigs(nextConfigs);
        setPvcs(nextPvcs);
        setError(undefined);
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Space style={{ width: "100%", justifyContent: "space-between" }}>
        <div>
        <Typography.Title level={3} style={{ marginBottom: 4 }}>
          Resource Support
        </Typography.Title>
        <Typography.Text type="secondary">
          Services, ConfigMaps, Secrets and PVCs in one compact workspace.
        </Typography.Text>
        </div>
        <Button onClick={() => void loadResources()} loading={loading}>
          Refresh
        </Button>
      </Space>

      <AsyncFeedback loading={loading} error={error}>
        <Row gutter={[16, 16]}>
          <Col span={24}>
            <Card title="Services">
              <Table
                rowKey="name"
                pagination={false}
                dataSource={services}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Type", dataIndex: "type" },
                  { title: "Cluster IP", dataIndex: "clusterIP" },
                  { title: "External IP", dataIndex: "externalIP" },
                  { title: "Ports", dataIndex: "ports" },
                  { title: "Created", dataIndex: "createdAt" }
                ]}
              />
            </Card>
          </Col>

          <Col span={24}>
            <Card title="ConfigMaps and Secrets">
              <Table
                rowKey={(record) => `${record.kind}-${record.name}`}
                pagination={false}
                dataSource={configs}
                columns={[
                  { title: "Kind", dataIndex: "kind" },
                  { title: "Name", dataIndex: "name" },
                  { title: "Keys", dataIndex: "keys" },
                  {
                    title: "Visibility",
                    render: (_, record) => <Tag color={record.masked ? "orange" : "blue"}>{record.masked ? "Masked" : "Visible"}</Tag>
                  },
                  { title: "Created", dataIndex: "createdAt" }
                ]}
              />
            </Card>
          </Col>

          <Col span={24}>
            <Card title="PersistentVolumeClaims">
              <Table
                rowKey="name"
                pagination={false}
                dataSource={pvcs}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Status", dataIndex: "status" },
                  { title: "Capacity", dataIndex: "capacity" },
                  { title: "Storage Class", dataIndex: "storageClass" },
                  { title: "Mounted Pods", render: (_, record) => record.mountedPods.join(", ") || "-" },
                  { title: "Created", dataIndex: "createdAt" }
                ]}
              />
            </Card>
          </Col>
        </Row>
      </AsyncFeedback>
    </Space>
  );
}
