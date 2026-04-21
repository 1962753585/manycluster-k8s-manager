import { Alert, Skeleton, Space, Spin } from "antd";
import type { PropsWithChildren } from "react";

type AsyncFeedbackProps = PropsWithChildren<{
  loading?: boolean;
  error?: string;
}>;

export function AsyncFeedback({ loading, error, children }: AsyncFeedbackProps) {
  if (loading) {
    return (
      <Space direction="vertical" style={{ width: "100%" }} size="large">
        <Spin />
        <Skeleton active paragraph={{ rows: 6 }} />
      </Space>
    );
  }

  if (error) {
    return <Alert type="error" showIcon message="Load failed" description={error} />;
  }

  return <>{children}</>;
}
