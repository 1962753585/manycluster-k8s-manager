import { Card, Typography } from "antd";

type Props = {
  title: string;
  content: string;
  extra?: React.ReactNode;
};

export function YamlPreviewCard({ title, content, extra }: Props) {
  return (
    <Card title={title} extra={extra}>
      <Typography.Paragraph type="secondary">
        导出的清单会移除服务端生成的元数据，便于安全复用到 kubectl。
      </Typography.Paragraph>
      <pre
        style={{
          margin: 0,
          overflow: "auto",
          maxHeight: 480,
          padding: 16,
          background: "#0f172a",
          color: "#e2e8f0",
          borderRadius: 8
        }}
      >
        {content}
      </pre>
    </Card>
  );
}
