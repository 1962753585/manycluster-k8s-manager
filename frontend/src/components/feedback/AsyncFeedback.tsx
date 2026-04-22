import { Alert, Button, Empty, Skeleton, Space, Spin } from "antd";
import type { PropsWithChildren } from "react";

type AsyncFeedbackProps = PropsWithChildren<{
  loading?: boolean;
  busy?: boolean;
  error?: string;
  empty?: boolean;
  emptyDescription?: string;
  onRetry?: () => void;
  loadingTip?: string;
}>;

export function AsyncFeedback({
  loading,
  busy,
  error,
  empty,
  emptyDescription,
  onRetry,
  loadingTip,
  children
}: AsyncFeedbackProps) {
  if (loading) {
    return (
      <Space direction="vertical" style={{ width: "100%" }} size="large">
        <Spin tip={loadingTip} />
        <Skeleton active paragraph={{ rows: 6 }} />
      </Space>
    );
  }

  if (error) {
    return (
      <Alert
        type="error"
        showIcon
        message="加载失败"
        description={error}
        action={onRetry ? <Button onClick={onRetry}>重试</Button> : undefined}
      />
    );
  }

  if (empty) {
    return <Empty description={emptyDescription ?? "暂无数据"} />;
  }

  if (!busy) {
    return <>{children}</>;
  }

  return (
    <div style={{ position: "relative" }}>
      <div style={{ opacity: 0.58, pointerEvents: "none" }}>{children}</div>
      <div
        style={{
          position: "absolute",
          inset: 0,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          background: "rgba(255,255,255,0.48)",
          backdropFilter: "blur(2px)",
          borderRadius: 16
        }}
      >
        <Spin tip={loadingTip ?? "处理中..."} />
      </div>
    </div>
  );
}
