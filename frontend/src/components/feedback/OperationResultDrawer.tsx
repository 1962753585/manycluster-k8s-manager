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
      title={activeResult?.title ?? "操作结果"}
      onClose={clearActiveResult}
      extra={
        <Space>
          <Button onClick={clearActiveResult}>关闭</Button>
        </Space>
      }
    >
      <Paragraph>{activeResult?.description ?? "暂无详细信息。"}</Paragraph>
      {activeResult?.details ? (
        <div className="operation-result-block">
          <Text strong>详情</Text>
          <pre>{activeResult.details}</pre>
        </div>
      ) : null}
    </Drawer>
  );
}
