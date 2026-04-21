import { Button, Card, Flex, Input, Typography } from "antd";

type Props = {
  title: string;
  value: string;
  onChange: (value: string) => void;
  onFormat?: () => void;
  extra?: React.ReactNode;
  disabled?: boolean;
};

export function YamlEditorCard({ title, value, onChange, onFormat, extra, disabled }: Props) {
  return (
    <Card
      title={title}
      extra={
        <Flex gap={8}>
          {extra}
          {onFormat ? <Button onClick={onFormat}>Format</Button> : null}
        </Flex>
      }
    >
      <Typography.Paragraph type="secondary" style={{ marginTop: 0 }}>
        Monaco is not wired yet in the current workspace dependencies, so this module uses a multiline editor shell that can be replaced without changing page contracts.
      </Typography.Paragraph>
      <Input.TextArea
        value={value}
        disabled={disabled}
        onChange={(event) => onChange(event.target.value)}
        autoSize={{ minRows: 18, maxRows: 28 }}
        spellCheck={false}
        style={{ fontFamily: "SFMono-Regular, Consolas, monospace" }}
      />
    </Card>
  );
}
