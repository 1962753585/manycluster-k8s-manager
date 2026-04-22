import { Button, Card, Descriptions, Drawer, Space, Table, Tag, Typography } from "antd";

import type { WorkloadDetail } from "../../../services/workload-service";
import { ExportYamlButton } from "../../yaml-center/components/ExportYamlButton";
import type { WorkloadActionMode } from "../components/WorkloadActionModals";

type WorkloadDetailPageProps = {
  clusterId?: string;
  workload?: WorkloadDetail;
  open: boolean;
  busy?: boolean;
  onClose: () => void;
  onOpenPod: (podName: string) => void;
  onOpenAction: (mode: WorkloadActionMode) => void;
};

export function WorkloadDetailPage({
  clusterId,
  workload,
  open,
  busy,
  onClose,
  onOpenPod,
  onOpenAction
}: WorkloadDetailPageProps) {
  return (
    <Drawer
      destroyOnClose
      width={960}
      title={workload ? `${workload.kind} ${workload.name}` : "工作负载详情"}
      open={open}
      onClose={onClose}
    >
      {workload ? (
        <Space direction="vertical" size="large" style={{ width: "100%" }}>
          <Card size="small" title="操作栏">
            <Space wrap>
              <Button onClick={() => onOpenAction("scale")} disabled={busy}>
                扩缩容
              </Button>
              <Button onClick={() => onOpenAction("restart")} disabled={busy}>
                重启
              </Button>
              <Button
                onClick={() => onOpenAction("rollback")}
                disabled={
                  busy ||
                  (workload.kind !== "Deployment" &&
                    workload.kind !== "StatefulSet")
                }
              >
                回滚
              </Button>
              <Button onClick={() => onOpenAction("yaml")} disabled={busy}>
                编辑 YAML
              </Button>
              <ExportYamlButton
                size="middle"
                clusterId={clusterId}
                namespace={workload.namespace}
                kind={workload.kind}
                name={workload.name}
                disabled={busy}
              />
              <Button danger onClick={() => onOpenAction("delete")} disabled={busy}>
                删除
              </Button>
            </Space>
          </Card>

          <Descriptions bordered size="small" column={2}>
            <Descriptions.Item label="类型">{workload.kind}</Descriptions.Item>
            <Descriptions.Item label="命名空间">
              {workload.namespace}
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag color={statusColor(workload.status)}>{workload.status}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="副本数">
              {workload.replicas}
            </Descriptions.Item>
            <Descriptions.Item label="发布策略">
              {workload.strategy || "-"}
            </Descriptions.Item>
            <Descriptions.Item label="创建时间">
              {workload.createdAt}
            </Descriptions.Item>
          </Descriptions>

          <Card size="small" title="标签">
            <Space wrap>
              {renderKeyValueTags(workload.labels, "当前没有标签。")}
            </Space>
          </Card>

          <Card size="small" title="注解">
            <Space wrap>
              {renderKeyValueTags(
                workload.annotations,
                "当前没有注解。"
              )}
            </Space>
          </Card>

          <Card size="small" title="容器">
            <Table
              rowKey="name"
              pagination={false}
              dataSource={workload.containers}
              columns={[
                { title: "名称", dataIndex: "name", width: 160 },
                { title: "镜像", dataIndex: "image" },
                {
                  title: "端口",
                  width: 140,
                  render: (_, record) => record.ports.join(", ") || "-"
                },
                { title: "资源", dataIndex: "resources" }
              ]}
            />
          </Card>

          <Card size="small" title="Pod 列表">
            <Table
              rowKey="name"
              pagination={false}
              dataSource={workload.pods}
              columns={[
                { title: "名称", dataIndex: "name" },
                { title: "状态", dataIndex: "status", width: 140 },
                { title: "节点", dataIndex: "nodeName", width: 180 },
                { title: "IP", dataIndex: "podIP", width: 160 },
                { title: "创建时间", dataIndex: "createdAt", width: 220 },
                {
                  title: "操作",
                  width: 120,
                  render: (_, record) => (
                    <Button onClick={() => onOpenPod(record.name)} disabled={busy}>
                      Pod 详情
                    </Button>
                  )
                }
              ]}
            />
          </Card>

          <Card size="small" title="事件">
            <Table
              rowKey={(record) =>
                `${record.timestamp}-${record.reason}-${record.message}`
              }
              pagination={false}
              dataSource={workload.events}
              columns={[
                { title: "类型", dataIndex: "type", width: 120 },
                { title: "原因", dataIndex: "reason", width: 180 },
                { title: "消息", dataIndex: "message" },
                { title: "时间", dataIndex: "timestamp", width: 220 }
              ]}
            />
          </Card>
        </Space>
      ) : null}
    </Drawer>
  );
}

function renderKeyValueTags(values: Record<string, string>, emptyText: string) {
  if (Object.keys(values).length === 0) {
    return <Typography.Text type="secondary">{emptyText}</Typography.Text>;
  }

  return Object.entries(values).map(([key, value]) => (
    <Tag key={key}>{`${key}=${value}`}</Tag>
  ));
}

function statusColor(status: WorkloadDetail["status"]) {
  if (status === "Healthy") {
    return "green";
  }
  if (status === "Warning") {
    return "orange";
  }
  return "red";
}
