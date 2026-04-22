import { useEffect, useState } from "react";
import { Button, Card, Descriptions, Drawer, Space, Table, Tag } from "antd";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { podService, type PodDetail } from "../../../services/pod-service";

type PodDetailPageProps = {
  clusterId?: string;
  namespace?: string;
  podName?: string;
  open: boolean;
  onClose: () => void;
};

export function PodDetailPage({
  clusterId,
  namespace,
  podName,
  open,
  onClose
}: PodDetailPageProps) {
  const [detail, setDetail] = useState<PodDetail>();
  const [logs, setLogs] = useState<string[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();

  useEffect(() => {
    if (!open || !clusterId || !namespace || !podName) {
      return;
    }

    void loadPod(clusterId, namespace, podName);
  }, [clusterId, namespace, open, podName]);

  return (
    <Drawer
      destroyOnClose
      width={880}
      title={podName ? `Pod ${podName}` : "Pod 详情"}
      open={open}
      onClose={onClose}
      extra={
        <Button
          onClick={() =>
            clusterId && namespace && podName
              ? void loadPod(clusterId, namespace, podName)
              : undefined
          }
          loading={loading}
        >
          刷新
        </Button>
      }
    >
      <AsyncFeedback
        loading={loading}
        error={error}
        empty={!detail}
        emptyDescription="请先在工作负载详情中选择一个 Pod。"
      >
        {detail ? (
          <Space direction="vertical" size="large" style={{ width: "100%" }}>
            <Descriptions bordered size="small" column={2}>
              <Descriptions.Item label="命名空间">
                {detail.namespace}
              </Descriptions.Item>
              <Descriptions.Item label="阶段">
                <Tag color={podPhaseColor(detail.phase)}>{detail.phase}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label="节点">
                {detail.nodeName}
              </Descriptions.Item>
              <Descriptions.Item label="Pod IP">{detail.podIP}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="日志流">
              <pre
                style={{
                  margin: 0,
                  padding: 16,
                  maxHeight: 360,
                  overflow: "auto",
                  background: "#020617",
                  color: "#e2e8f0",
                  borderRadius: 8,
                  whiteSpace: "pre-wrap"
                }}
              >
                {logs.length > 0 ? logs.join("\n") : "当前没有返回日志内容。"}
              </pre>
            </Card>

            <Card size="small" title="事件">
              <Table
                rowKey={(record) =>
                  `${record.timestamp}-${record.reason}-${record.message}`
                }
                pagination={false}
                dataSource={detail.events}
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
      </AsyncFeedback>
    </Drawer>
  );

  async function loadPod(nextClusterId: string, nextNamespace: string, nextPodName: string) {
    setLoading(true);
    try {
      const [pod, podLogs] = await Promise.all([
        podService.getPod(nextClusterId, nextNamespace, nextPodName),
        podService.streamLogs(nextClusterId, nextNamespace, nextPodName)
      ]);
      setDetail(pod);
      setLogs(podLogs);
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载 Pod 详情失败");
    } finally {
      setLoading(false);
    }
  }
}

function podPhaseColor(phase: string) {
  const lowered = phase.toLowerCase();
  if (lowered.includes("run") || lowered.includes("succeed")) {
    return "green";
  }
  if (lowered.includes("pending") || lowered.includes("init")) {
    return "orange";
  }
  return "red";
}
