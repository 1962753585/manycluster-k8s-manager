import { Alert, Button, Modal, Space, Typography } from "antd";

import { MonacoYamlEditor } from "./MonacoYamlEditor";

type YamlResourceEditorModalProps = {
  open: boolean;
  title: string;
  description: string;
  value: string;
  busy?: boolean;
  loading?: boolean;
  onChange: (value: string) => void;
  onFormat: () => void;
  onCancel: () => void;
  onSubmit: () => void;
};

export function YamlResourceEditorModal(props: YamlResourceEditorModalProps) {
  const {
    open,
    title,
    description,
    value,
    busy,
    loading,
    onChange,
    onFormat,
    onCancel,
    onSubmit
  } = props;

  return (
    <Modal
      destroyOnClose
      title={title}
      open={open}
      width={1040}
      styles={{ body: { paddingTop: 12 } }}
      okText="保存 YAML"
      okButtonProps={{ loading: busy, disabled: loading || !value.trim() }}
      cancelButtonProps={{ disabled: busy }}
      onCancel={onCancel}
      onOk={onSubmit}
    >
      <Space direction="vertical" size="middle" style={{ width: "100%" }}>
        <Alert type="info" showIcon message="编辑目标" description={description} />
        <Typography.Text type="secondary">
          保存会将当前 YAML 直接提交到集群，请确认 `apiVersion`、`kind`、`metadata.name` 和命名空间保持正确。
        </Typography.Text>
        <MonacoYamlEditor
          title="YAML 编辑器"
          value={value}
          onChange={onChange}
          onFormat={onFormat}
          disabled={loading}
          extra={loading ? <Button loading type="text">加载中</Button> : undefined}
        />
      </Space>
    </Modal>
  );
}
