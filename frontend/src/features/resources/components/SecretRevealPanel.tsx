import { EyeInvisibleOutlined, EyeOutlined } from "@ant-design/icons";
import { Button, Descriptions, Space, Tag, Typography } from "antd";

import type { ConfigDetail } from "../../../services/resource-service";

type SecretRevealPanelProps = {
  secret?: ConfigDetail;
  revealed: boolean;
  busy?: boolean;
  onToggle: () => void;
};

export function SecretRevealPanel(props: SecretRevealPanelProps) {
  const { secret, revealed, busy, onToggle } = props;

  if (!secret) {
    return null;
  }

  return (
    <Space direction="vertical" size="middle" style={{ width: "100%" }}>
      <Space style={{ justifyContent: "space-between", width: "100%" }}>
        <Typography.Text strong>Secret values stay masked until you reveal them in this drawer.</Typography.Text>
        <Button
          icon={revealed ? <EyeInvisibleOutlined /> : <EyeOutlined />}
          loading={busy}
          onClick={onToggle}
        >
          {revealed ? "Hide" : "Reveal"}
        </Button>
      </Space>
      <Descriptions bordered column={1} size="small">
        {Object.entries(secret.data).map(([key, value]) => (
          <Descriptions.Item
            key={key}
            label={
              <Space>
                <span>{key}</span>
                <Tag color={revealed ? "green" : "orange"}>{revealed ? "Visible" : "Masked"}</Tag>
              </Space>
            }
          >
            <Typography.Text code copyable={revealed ? { text: value } : false}>
              {revealed ? value : "******"}
            </Typography.Text>
          </Descriptions.Item>
        ))}
      </Descriptions>
    </Space>
  );
}
