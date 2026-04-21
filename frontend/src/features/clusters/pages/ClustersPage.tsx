import { useEffect, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, Space, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import { clusterService, type ClusterOverview, type ClusterSummary } from "../../../services/cluster-service";
import { useAppContextStore } from "../../../store/app-context";

const statusColors: Record<ClusterSummary["status"], string> = {
  online: "green",
  offline: "red",
  disabled: "default"
};

export function ClustersPage() {
  const [clusters, setClusters] = useState<ClusterSummary[]>([]);
  const [selected, setSelected] = useState<ClusterOverview>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const setCluster = useAppContextStore((state) => state.setCluster);

  useEffect(() => {
    setLoading(true);
    void clusterService
      .listClusters()
      .then((items) => {
        setClusters(items);
        setError(undefined);
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  const columns: ColumnsType<ClusterSummary> = [
    { title: "Alias", dataIndex: "alias" },
    {
      title: "Status",
      render: (_, record) => <Tag color={statusColors[record.status]}>{record.status}</Tag>
    },
    { title: "Version", dataIndex: "version" },
    { title: "Nodes", dataIndex: "nodeCount" },
    { title: "Namespaces", dataIndex: "namespaceCount" },
    {
      title: "Labels",
      render: (_, record) => <Space wrap>{record.labels.map((label) => <Tag key={label}>{label}</Tag>)}</Space>
    },
    {
      title: "Action",
      render: (_, record) => (
        <Space>
          <Button
            onClick={() => {
              setCluster(record.id);
              void clusterService.getClusterOverview(record.id).then(setSelected);
            }}
          >
            Overview
          </Button>
          <Button onClick={() => void clusterService.recheckCluster(record.id)}>Recheck</Button>
        </Space>
      )
    }
  ];

  const filtered = clusters.filter((cluster) =>
    [cluster.alias, cluster.server, ...cluster.labels].join(" ").toLowerCase().includes(searchTerm.toLowerCase())
  );

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={3} style={{ marginBottom: 4 }}>
            Clusters
          </Typography.Title>
          <Typography.Text type="secondary">
            Existing clusters only. Offline clusters stay visible but actions should be avoided.
          </Typography.Text>
        </div>
        <ResourceSearchBar
          placeholder="Search by alias, server or label"
          width={360}
          value={searchTerm}
          onChange={setSearchTerm}
        />
      </Flex>

      <AsyncFeedback loading={loading} error={error}>
        <Card>
          <Table rowKey="id" columns={columns} dataSource={filtered} pagination={false} />
        </Card>
      </AsyncFeedback>

      <Drawer title={selected?.alias ?? "Cluster overview"} width={720} open={Boolean(selected)} onClose={() => setSelected(undefined)}>
        {selected ? (
          <Space direction="vertical" size="large" style={{ width: "100%" }}>
            <Descriptions bordered column={2}>
              <Descriptions.Item label="Server">{selected.server}</Descriptions.Item>
              <Descriptions.Item label="Version">{selected.version}</Descriptions.Item>
              <Descriptions.Item label="Nodes">{selected.nodeCount}</Descriptions.Item>
              <Descriptions.Item label="Namespaces">{selected.namespaceCount}</Descriptions.Item>
              <Descriptions.Item label="Last Check">{selected.lastCheckedAt}</Descriptions.Item>
              <Descriptions.Item label="Notes">{selected.notes ?? "-"}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="Core Resources">
              <Space wrap>
                {selected.resourceCounts.map((item) => (
                  <Tag key={item.kind} color="blue">
                    {item.kind}: {item.count}
                  </Tag>
                ))}
              </Space>
            </Card>

            <Card size="small" title="Namespaces">
              <Space wrap>
                {selected.namespaces.map((item) => (
                  <Tag key={item}>{item}</Tag>
                ))}
              </Space>
            </Card>

            <Card size="small" title="Nodes">
              <Table
                rowKey="name"
                pagination={false}
                dataSource={selected.nodes}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Version", dataIndex: "version" },
                  { title: "Internal IP", dataIndex: "internalIP" },
                  {
                    title: "Ready",
                    render: (_, record) => <Tag color={record.ready ? "green" : "red"}>{record.ready ? "Yes" : "No"}</Tag>
                  }
                ]}
              />
            </Card>
          </Space>
        ) : null}
      </Drawer>
    </Space>
  );
}
