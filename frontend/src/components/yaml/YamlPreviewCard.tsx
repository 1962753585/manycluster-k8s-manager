import { Card, Typography } from "antd";

type Props = {
  title: string;
  content: string;
};

export function YamlPreviewCard({ title, content }: Props) {
  return (
    <Card title={title}>
      <Typography.Paragraph type="secondary">
        Exported manifests are sanitized for kubectl-safe reuse by removing server-generated metadata.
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
