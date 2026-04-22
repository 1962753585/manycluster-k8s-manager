import { Alert, Input, Modal, Space, Typography } from "antd";
import { useMemo, useState } from "react";

import type { ClusterSummary } from "../../../services/cluster-service";

type ClusterActionModalProps = {
  action: "disable" | "delete";
  cluster?: ClusterSummary;
  loading?: boolean;
  open: boolean;
  onCancel: () => void;
  onConfirm: () => Promise<void> | void;
};

export function ClusterActionModal(props: ClusterActionModalProps) {
  const { action, cluster, loading, open, onCancel, onConfirm } = props;
  const [confirmValue, setConfirmValue] = useState("");

  const matched = useMemo(() => confirmValue.trim() === (cluster?.alias ?? ""), [cluster?.alias, confirmValue]);

  const title = action === "delete" ? "删除集群连接" : "停用集群";
  const description =
    action === "delete"
      ? "这里只会删除平台保存的接入记录，不会删除真实的 Kubernetes 集群。"
      : "停用后集群仍会保留在平台中，但会从可执行操作流程中隐藏，直到重新启用。";

  return (
    <Modal
      destroyOnClose
      open={open}
      title={title}
      okText={action === "delete" ? "删除平台记录" : "停用集群"}
      okButtonProps={{ danger: true, disabled: !matched, loading }}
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
        <Alert type="warning" showIcon message={description} />
        <Typography.Paragraph style={{ marginBottom: 0 }}>
          如需继续，请准确输入集群别名：
          <Typography.Text strong> {cluster?.alias ?? "-"}</Typography.Text>
        </Typography.Paragraph>
        <Input
          placeholder="输入集群别名以确认"
          value={confirmValue}
          onChange={(event) => setConfirmValue(event.target.value)}
        />
      </Space>
    </Modal>
  );
}
