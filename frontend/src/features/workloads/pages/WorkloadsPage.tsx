import { useEffect, useMemo, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, InputNumber, Popconfirm, Segmented, Space, Table, Tag, Typography } from "antd";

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
  const [scaleValue, setScaleValue] = useState<number>(1);
  const [actionBusy, setActionBusy] = useState(false);
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const pushFeedback = useAppContextStore((state) => state.pushFeedback);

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
                            setScaleValue(extractReplicaTarget(detail.replicas));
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
                    <Button
                      onClick={() =>
                        void runAction(async () => {
                          await workloadService.restart(activeClusterId ?? "", record.namespace, record.kind, record.name);
                          pushFeedback({
                            id: crypto.randomUUID(),
                            status: "success",
                            title: `Restarted ${record.kind}/${record.name}`
                          });
                        })
                      }
                    >
                      Restart
                    </Button>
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
            <Card size="small" title="Actions">
              <Space wrap>
                <InputNumber min={0} value={scaleValue} onChange={(value) => setScaleValue(value ?? 0)} />
                <Button
                  loading={actionBusy}
                  onClick={() =>
                    void runAction(async () => {
                      await workloadService.scale(
                        activeClusterId ?? "",
                        selected.namespace,
                        selected.kind,
                        selected.name,
                        scaleValue
                      );
                      pushFeedback({
                        id: crypto.randomUUID(),
                        status: "success",
                        title: `Scaled ${selected.kind}/${selected.name} to ${scaleValue}`
                      });
                    })
                  }
                >
                  Scale
                </Button>
                <Button
                  loading={actionBusy}
                  onClick={() =>
                    void runAction(async () => {
                      await workloadService.restart(activeClusterId ?? "", selected.namespace, selected.kind, selected.name);
                      pushFeedback({
                        id: crypto.randomUUID(),
                        status: "success",
                        title: `Restarted ${selected.kind}/${selected.name}`
                      });
                    })
                  }
                >
                  Restart
                </Button>
                <Button
                  loading={actionBusy}
                  onClick={() =>
                    void runAction(async () => {
                      const content = await workloadService.exportYaml(
                        activeClusterId ?? "",
                        selected.namespace,
                        selected.kind,
                        selected.name
                      );
                      await navigator.clipboard.writeText(content);
                      pushFeedback({
                        id: crypto.randomUUID(),
                        status: "success",
                        title: `Copied YAML for ${selected.kind}/${selected.name}`
                      });
                    })
                  }
                >
                  Copy YAML
                </Button>
                <Popconfirm
                  title={`Delete ${selected.kind}/${selected.name}?`}
                  description="This only deletes the workload resource. Confirm carefully."
                  onConfirm={() =>
                    void runAction(async () => {
                      await workloadService.deleteWorkload(
                        activeClusterId ?? "",
                        selected.namespace,
                        selected.kind,
                        selected.name
                      );
                      pushFeedback({
                        id: crypto.randomUUID(),
                        status: "success",
                        title: `Deleted ${selected.kind}/${selected.name}`
                      });
                      setSelected(undefined);
                    })
                  }
                >
                  <Button danger loading={actionBusy}>
                    Delete
                  </Button>
                </Popconfirm>
              </Space>
            </Card>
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

  async function runAction(action: () => Promise<void>) {
    setActionBusy(true);
    try {
      await action();
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Action failed");
    } finally {
      setActionBusy(false);
    }
  }
}

function extractReplicaTarget(value: string): number {
  const first = value.split("/")[0];
  const parsed = Number(first);
  return Number.isFinite(parsed) ? parsed : 1;
}
