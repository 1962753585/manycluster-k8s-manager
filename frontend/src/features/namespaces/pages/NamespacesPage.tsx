import { useEffect, useMemo, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, Progress, Space, Table, Tag, Typography } from "antd";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import { namespaceService, type NamespaceSummary } from "../../../services/namespace-service";
import { useAppContextStore } from "../../../store/app-context";

export function NamespacesPage() {
  const [namespaces, setNamespaces] = useState<NamespaceSummary[]>([]);
  const [selected, setSelected] = useState<NamespaceSummary>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const setNamespace = useAppContextStore((state) => state.setNamespace);

  useEffect(() => {
    setLoading(true);
    void namespaceService
      .listNamespaces(activeClusterId)
      .then((items) => {
        setNamespaces(items);
        setError(undefined);
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, [activeClusterId]);

  const filtered = useMemo(
    () => namespaces.filter((item) => item.name.toLowerCase().includes(searchTerm.toLowerCase())),
    [namespaces, searchTerm]
  );

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={3} style={{ marginBottom: 4 }}>
            Namespaces
          </Typography.Title>
          <Typography.Text type="secondary">
            Cluster-aware namespace list with quota and resource overview.
          </Typography.Text>
        </div>
        <ResourceSearchBar
          placeholder="Search namespace"
          value={searchTerm}
          onChange={setSearchTerm}
        />
      </Flex>

      <AsyncFeedback loading={loading} error={error}>
        <Card>
          <Table
            rowKey="name"
            pagination={false}
            dataSource={filtered}
            columns={[
              { title: "Name", dataIndex: "name" },
              { title: "Status", render: (_, record) => <Tag color={record.status === "Active" ? "green" : "orange"}>{record.status}</Tag> },
              { title: "Pods", dataIndex: "podCount" },
              { title: "Services", dataIndex: "serviceCount" },
              { title: "ConfigMaps", dataIndex: "configMapCount" },
              {
                title: "Action",
                render: (_, record) => (
                  <Space>
                    <Button
                      onClick={() => {
                        setNamespace(record.name);
                        setSelected(record);
                      }}
                    >
                      Overview
                    </Button>
                    <Button danger onClick={() => activeClusterId && void namespaceService.deleteNamespace(activeClusterId, record.name)}>
                      Delete
                    </Button>
                  </Space>
                )
              }
            ]}
          />
        </Card>
      </AsyncFeedback>

      <Drawer title={selected?.name ?? "Namespace overview"} width={640} open={Boolean(selected)} onClose={() => setSelected(undefined)}>
        {selected ? (
          <Space direction="vertical" style={{ width: "100%" }}>
            <Descriptions bordered column={1}>
              <Descriptions.Item label="Labels">
                <Space wrap>
                  {Object.entries(selected.labels).map(([key, value]) => (
                    <Tag key={key}>{`${key}=${value}`}</Tag>
                  ))}
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="Annotations">
                <Space wrap>
                  {Object.entries(selected.annotations).length
                    ? Object.entries(selected.annotations).map(([key, value]) => <Tag key={key}>{`${key}=${value}`}</Tag>)
                    : "-"}
                </Space>
              </Descriptions.Item>
            </Descriptions>

            {selected.quota ? (
              <Card size="small" title="Resource Quota">
                <Typography.Text>CPU {selected.quota.usedCpu} / {selected.quota.cpu}</Typography.Text>
                <Progress percent={Math.round((Number(selected.quota.usedCpu) / Number(selected.quota.cpu)) * 100)} />
                <Typography.Text>Memory {selected.quota.usedMemory} / {selected.quota.memory}</Typography.Text>
                <Progress percent={42} />
              </Card>
            ) : null}
          </Space>
        ) : null}
      </Drawer>
    </Space>
  );
}
