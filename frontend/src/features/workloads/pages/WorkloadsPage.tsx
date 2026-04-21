import { useEffect, useMemo, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, Segmented, Space, Table, Tag, Typography } from "antd";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import { podService } from "../../../services/pod-service";
import { workloadService, type WorkloadDetail, type WorkloadSummary } from "../../../services/workload-service";
import { useAppContextStore } from "../../../store/app-context";

export function WorkloadsPage() {
  const [workloads, setWorkloads] = useState<WorkloadSummary[]>([]);
  const [selected, setSelected] = useState<WorkloadDetail>();
  const [podLogs, setPodLogs] = useState<string[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const [statusFilter, setStatusFilter] = useState<string>("All");
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);

  useEffect(() => {
    setLoading(true);
    void workloadService
      .listWorkloads(activeClusterId, activeNamespace, statusFilter === "All" ? undefined : statusFilter)
      .then((items) => {
        setWorkloads(items);
        setError(undefined);
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, [activeClusterId, activeNamespace, statusFilter]);

  const filtered = useMemo(
    () =>
      workloads.filter((item) =>
        [item.kind, item.name, item.namespace, item.image].join(" ").toLowerCase().includes(searchTerm.toLowerCase())
      ),
    [workloads, searchTerm]
  );

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={3} style={{ marginBottom: 4 }}>
            Workloads
          </Typography.Title>
          <Typography.Text type="secondary">
            Deployment, StatefulSet, DaemonSet, Job and CronJob in one entry point.
          </Typography.Text>
        </div>
        <Space>
          <Segmented options={["All", "Healthy", "Warning", "Failed"]} value={statusFilter} onChange={(value) => setStatusFilter(String(value))} />
          <ResourceSearchBar
            placeholder="Search workload"
            width={300}
            value={searchTerm}
            onChange={setSearchTerm}
          />
        </Space>
      </Flex>

      <AsyncFeedback loading={loading} error={error}>
        <Card>
          <Table
            rowKey="uid"
            pagination={false}
            dataSource={filtered}
            columns={[
              { title: "Kind", dataIndex: "kind" },
              { title: "Name", dataIndex: "name" },
              { title: "Namespace", dataIndex: "namespace" },
              { title: "Status", render: (_, record) => <Tag color={record.status === "Healthy" ? "green" : record.status === "Warning" ? "orange" : "red"}>{record.status}</Tag> },
              { title: "Replicas", dataIndex: "replicas" },
              { title: "Image", dataIndex: "image" },
              {
                title: "Action",
                render: (_, record) => (
                  <Space>
                    <Button
                      onClick={() => {
                        void workloadService
                          .getWorkload(activeClusterId ?? "", record.namespace, record.kind, record.name)
                          .then(async (detail) => {
                            setSelected(detail);
                            const firstPod = detail.pods[0];
                            if (firstPod) {
                              setPodLogs(await podService.streamLogs(activeClusterId ?? "", detail.namespace, firstPod.name));
                            } else {
                              setPodLogs([]);
                            }
                            setError(undefined);
                          })
                          .catch((err: Error) => setError(err.message));
                      }}
                    >
                      Details
                    </Button>
                    <Button onClick={() => void workloadService.restart(activeClusterId ?? "", record.namespace, record.kind, record.name)}>Restart</Button>
                  </Space>
                )
              }
            ]}
          />
        </Card>
      </AsyncFeedback>

      <Drawer title={selected?.name ?? "Workload detail"} width={880} open={Boolean(selected)} onClose={() => setSelected(undefined)}>
        {selected ? (
          <Space direction="vertical" size="large" style={{ width: "100%" }}>
            <Descriptions bordered column={2}>
              <Descriptions.Item label="Namespace">{selected.namespace}</Descriptions.Item>
              <Descriptions.Item label="Strategy">{selected.strategy}</Descriptions.Item>
              <Descriptions.Item label="Replicas">{selected.replicas}</Descriptions.Item>
              <Descriptions.Item label="Created">{selected.createdAt}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="Containers">
              <Table
                rowKey="name"
                pagination={false}
                dataSource={selected.containers}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Image", dataIndex: "image" },
                  { title: "Ports", render: (_, record) => record.ports.join(", ") || "-" },
                  { title: "Resources", dataIndex: "resources" }
                ]}
              />
            </Card>

            <Card size="small" title="Pods">
              <Table
                rowKey="name"
                pagination={false}
                dataSource={selected.pods}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Status", dataIndex: "status" },
                  { title: "Node", dataIndex: "nodeName" },
                  { title: "IP", dataIndex: "podIP" },
                  { title: "Created", dataIndex: "createdAt" }
                ]}
              />
            </Card>

            <Card size="small" title="Events">
              <Table
                rowKey={(record) => `${record.reason}-${record.timestamp}`}
                pagination={false}
                dataSource={selected.events}
                columns={[
                  { title: "Type", dataIndex: "type" },
                  { title: "Reason", dataIndex: "reason" },
                  { title: "Message", dataIndex: "message" },
                  { title: "Timestamp", dataIndex: "timestamp" }
                ]}
              />
            </Card>

            <Card size="small" title="Pod Logs">
              <pre
                style={{
                  margin: 0,
                  padding: 16,
                  maxHeight: 320,
                  overflow: "auto",
                  background: "#020617",
                  color: "#e2e8f0",
                  borderRadius: 8
                }}
              >
                {podLogs.join("\n")}
              </pre>
            </Card>
          </Space>
        ) : null}
      </Drawer>
    </Space>
  );
}
