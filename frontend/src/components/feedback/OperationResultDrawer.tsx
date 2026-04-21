import { Button, Drawer, Space, Typography } from "antd";

import { useAppContextStore } from "../../store/app-context";

const { Paragraph, Text } = Typography;

export function OperationResultDrawer() {
  const activeResult = useAppContextStore((state) => state.activeResult);
  const clearActiveResult = useAppContextStore((state) => state.clearActiveResult);

  return (
    <Drawer
      width={420}
      open={Boolean(activeResult)}
      title={activeResult?.title ?? "Operation result"}
      onClose={clearActiveResult}
      extra={
        <Space>
          <Button onClick={clearActiveResult}>Close</Button>
        </Space>
      }
    >
      <Paragraph>{activeResult?.description ?? "No detail available."}</Paragraph>
      {activeResult?.details ? (
        <div className="operation-result-block">
          <Text strong>Detail</Text>
          <pre>{activeResult.details}</pre>
        </div>
      ) : null}
    </Drawer>
  );
}
