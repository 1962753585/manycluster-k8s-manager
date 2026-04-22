import { Button, Drawer, Form, Input, Space, Typography } from "antd";
import { useEffect, useMemo } from "react";

import type { NamespaceSummary } from "../../../services/namespace-service";

type NamespaceFormDrawerProps = {
  open: boolean;
  loading?: boolean;
  initialValues?: Pick<NamespaceSummary, "name" | "labels" | "annotations">;
  onClose: () => void;
  onSubmit: (values: { name: string; labels: Record<string, string>; annotations: Record<string, string> }) => Promise<void> | void;
};

type NamespaceFormValues = {
  name: string;
  labelsText?: string;
  annotationsText?: string;
};

export function NamespaceFormDrawer(props: NamespaceFormDrawerProps) {
  const { open, loading, initialValues, onClose, onSubmit } = props;
  const [form] = Form.useForm<NamespaceFormValues>();
  const editing = Boolean(initialValues);

  const normalized = useMemo<NamespaceFormValues>(
    () => ({
      name: initialValues?.name ?? "",
      labelsText: serializeMap(initialValues?.labels),
      annotationsText: serializeMap(initialValues?.annotations)
    }),
    [initialValues]
  );

  useEffect(() => {
    if (open) {
      form.setFieldsValue(normalized);
    } else {
      form.resetFields();
    }
  }, [form, normalized, open]);

  return (
    <Drawer
      destroyOnClose
      width={520}
      open={open}
      title={editing ? `编辑命名空间 ${initialValues?.name}` : "创建命名空间"}
      onClose={onClose}
      extra={
        <Space>
          <Button onClick={onClose}>取消</Button>
          <Button
            type="primary"
            loading={loading}
            onClick={() => {
              void form.validateFields().then(async (values) => {
                await onSubmit({
                  name: values.name,
                  labels: parseMap(values.labelsText),
                  annotations: parseMap(values.annotationsText)
                });
              });
            }}
          >
            {editing ? "保存" : "创建"}
          </Button>
        </Space>
      }
    >
      <Space direction="vertical" size="large" style={{ width: "100%" }}>
        <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
          删除命名空间需要单独操作，并且始终需要二次确认。
        </Typography.Paragraph>
        <Form layout="vertical" form={form} initialValues={normalized}>
          <Form.Item
            label="命名空间名称"
            name="name"
            rules={[{ required: true, message: "请输入命名空间名称" }]}
          >
            <Input disabled={editing} placeholder="例如：platform" />
          </Form.Item>
          <Form.Item label="标签" name="labelsText">
            <Input.TextArea rows={6} placeholder={"team=platform\nenv=dev"} />
          </Form.Item>
          <Form.Item label="注解" name="annotationsText">
            <Input.TextArea rows={6} placeholder={"owner=ops\nsource=console"} />
          </Form.Item>
        </Form>
      </Space>
    </Drawer>
  );
}

function serializeMap(value?: Record<string, string>) {
  return Object.entries(value ?? {})
    .map(([key, item]) => `${key}=${item}`)
    .join("\n");
}

function parseMap(value?: string) {
  return (value ?? "")
    .split("\n")
    .map((item) => item.trim())
    .filter(Boolean)
    .reduce<Record<string, string>>((result, item) => {
      const [key, rest] = item.split("=");
      result[key.trim()] = (rest ?? "").trim();
      return result;
    }, {});
}
