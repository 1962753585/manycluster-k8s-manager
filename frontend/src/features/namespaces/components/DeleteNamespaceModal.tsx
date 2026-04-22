import { Alert, Input, Modal, Space, Table, Typography } from "antd";
import axios from "axios";
import { useEffect, useMemo, useState } from "react";

type DeleteRisk = {
  namespace: string;
  hasResourceQuota: boolean;
  blockingCounts: Record<string, number>;
};

type DeleteNamespaceModalProps = {
  clusterId?: string;
  namespace?: string;
  loading?: boolean;
  open: boolean;
  onCancel: () => void;
  onConfirm: () => Promise<void> | void;
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 8000
});

export function DeleteNamespaceModal(props: DeleteNamespaceModalProps) {
  const { clusterId, namespace, loading, open, onCancel, onConfirm } = props;
  const [risk, setRisk] = useState<DeleteRisk>();
  const [fetching, setFetching] = useState(false);
  const [confirmValue, setConfirmValue] = useState("");

  useEffect(() => {
    if (!open || !clusterId || !namespace) {
      setRisk(undefined);
      return;
    }

    setFetching(true);
    void client
      .get<{ data: DeleteRisk }>(`/clusters/${clusterId}/namespaces/${namespace}/delete-risk`)
      .then(({ data }) => setRisk(data.data))
      .catch(() =>
        setRisk({
          namespace,
          hasResourceQuota: false,
          blockingCounts: {}
        })
      )
      .finally(() => setFetching(false));
  }, [clusterId, namespace, open]);

  const rows = useMemo(
    () =>
      Object.entries(risk?.blockingCounts ?? {}).map(([kind, count]) => ({
        key: kind,
        kind,
        count
      })),
    [risk?.blockingCounts]
  );

  const matched = confirmValue.trim() === (namespace ?? "");

  return (
    <Modal
      destroyOnClose
      open={open}
      title={`删除命名空间 ${namespace ?? ""}`}
      okText="删除命名空间"
      okButtonProps={{ danger: true, loading, disabled: !matched }}
      cancelText="取消"
      onCancel={() => {
        setConfirmValue("");
        onCancel();
      }}
      onOk={async () => {
        await onConfirm();
        setConfirmValue("");
      }}
    >
      <Space direction="vertical" size="middle" style={{ width: "100%" }}>
        <Alert
          type="warning"
          showIcon
          message="该操作只会删除已连接集群中的命名空间，请先确认当前资源数量。"
        />
        {risk?.hasResourceQuota ? (
          <Alert type="info" showIcon message="该命名空间当前至少存在一个 ResourceQuota 对象。" />
        ) : null}
        <Table
          size="small"
          loading={fetching}
          pagination={false}
          rowKey="key"
          dataSource={rows}
          locale={{ emptyText: "当前没有返回资源数量信息。" }}
          columns={[
            { title: "资源类型", dataIndex: "kind" },
            { title: "数量", dataIndex: "count" }
          ]}
        />
        <Typography.Paragraph style={{ marginBottom: 0 }}>
          如需继续，请准确输入命名空间名称：
          <Typography.Text strong> {namespace ?? "-"}</Typography.Text>
        </Typography.Paragraph>
        <Input
          placeholder="输入命名空间名称以确认"
          value={confirmValue}
          onChange={(event) => setConfirmValue(event.target.value)}
        />
      </Space>
    </Modal>
  );
}
