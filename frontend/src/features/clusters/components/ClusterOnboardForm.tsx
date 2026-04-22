import { InboxOutlined } from "@ant-design/icons";
import {
  Button,
  Divider,
  Drawer,
  Form,
  Input,
  Radio,
  Space,
  Typography,
  Upload
} from "antd";
import { useEffect, useMemo } from "react";

import type { ClusterUpsertPayload } from "../../../services/cluster-service";

type ClusterOnboardFormProps = {
  open: boolean;
  loading?: boolean;
  initialValues?: ClusterUpsertPayload;
  onClose: () => void;
  onSubmit: (values: ClusterUpsertPayload) => Promise<void> | void;
};

type ClusterFormValues = ClusterUpsertPayload & {
  mode: "kubeconfig" | "token";
  labelsText?: string;
};

export function ClusterOnboardForm(props: ClusterOnboardFormProps) {
  const { open, loading, initialValues, onClose, onSubmit } = props;
  const [form] = Form.useForm<ClusterFormValues>();

  const editing = Boolean(initialValues);
  const mode = Form.useWatch("mode", form) ?? (initialValues?.kubeconfig ? "kubeconfig" : "token");

  const normalizedInitials = useMemo<ClusterFormValues>(
    () => ({
      mode: initialValues?.kubeconfig ? "kubeconfig" : "token",
      alias: initialValues?.alias ?? "",
      server: initialValues?.server ?? "",
      token: initialValues?.token ?? "",
      kubeconfig: initialValues?.kubeconfig ?? "",
      contextName: initialValues?.contextName ?? "",
      notes: initialValues?.notes ?? "",
      labels: initialValues?.labels ?? [],
      labelsText: (initialValues?.labels ?? []).join("\n")
    }),
    [initialValues]
  );

  useEffect(() => {
    if (open) {
      form.setFieldsValue(normalizedInitials);
    } else {
      form.resetFields();
    }
  }, [form, normalizedInitials, open]);

  return (
    <Drawer
      destroyOnClose
      width={560}
      open={open}
      title={editing ? "编辑集群信息" : "接入集群"}
      onClose={onClose}
      extra={
        <Space>
          <Button onClick={onClose}>取消</Button>
          <Button
            type="primary"
            loading={loading}
            onClick={() => {
              void form.validateFields().then(async (values) => {
                const labels = parseLabels(values.labelsText);
                await onSubmit({
                  alias: values.alias,
                  server: values.server,
                  token: values.token,
                  kubeconfig: values.kubeconfig,
                  contextName: values.contextName,
                  notes: values.notes,
                  labels
                });
              });
            }}
          >
            {editing ? "保存" : "连接"}
          </Button>
        </Space>
      }
    >
      <Space direction="vertical" size="large" style={{ width: "100%" }}>
        <Typography.Paragraph type="secondary" style={{ marginBottom: 0 }}>
          仅支持接入已有集群。凭据只用于平台访问，不会创建新集群。
        </Typography.Paragraph>

        <Form form={form} layout="vertical" initialValues={normalizedInitials}>
          {!editing ? (
            <Form.Item name="mode" label="接入方式">
              <Radio.Group
                options={[
                  { label: "上传 kubeconfig", value: "kubeconfig" },
                  { label: "API Server + Token", value: "token" }
                ]}
                optionType="button"
              />
            </Form.Item>
          ) : null}

          <Form.Item
            name="alias"
            label="集群别名"
            rules={[{ required: true, message: "请输入集群别名" }]}
          >
            <Input placeholder="生产集群" />
          </Form.Item>

          {!editing && mode === "kubeconfig" ? (
            <>
              <Form.Item
                name="kubeconfig"
                label="Kubeconfig 内容"
                rules={[{ required: true, message: "请粘贴或上传 kubeconfig" }]}
              >
                <Input.TextArea rows={10} placeholder="apiVersion: v1..." />
              </Form.Item>

              <Upload
                accept=".yaml,.yml,.conf,.txt"
                beforeUpload={(file) => {
                  void file.text().then((content) => {
                    form.setFieldValue("kubeconfig", content);
                  });
                  return false;
                }}
                maxCount={1}
                showUploadList={false}
              >
                <Button icon={<InboxOutlined />}>导入 kubeconfig 文件</Button>
              </Upload>

              <Form.Item name="contextName" label="可选 context 名称">
                <Input placeholder="留空则使用首个选中的 context" />
              </Form.Item>
            </>
          ) : null}

          {!editing && mode === "token" ? (
            <>
              <Form.Item
                name="server"
                label="API Server"
                rules={[{ required: true, message: "请输入 API Server 地址" }]}
              >
                <Input placeholder="https://10.0.0.1:6443" />
              </Form.Item>

              <Form.Item
                name="token"
                label="Bearer Token"
                rules={[{ required: true, message: "请输入 Token" }]}
              >
                <Input.Password placeholder="粘贴 service account token" visibilityToggle />
              </Form.Item>
            </>
          ) : null}

          <Divider />

          <Form.Item name="labelsText" label="标签">
            <Input.TextArea
              rows={5}
              placeholder={"env=prod\nregion=sh"}
            />
          </Form.Item>

          <Form.Item name="notes" label="备注">
            <Input.TextArea rows={4} placeholder="说明该集群接入平台的原因或用途" />
          </Form.Item>
        </Form>
      </Space>
    </Drawer>
  );
}

function parseLabels(value?: string) {
  return (value ?? "")
    .split("\n")
    .map((item) => item.trim())
    .filter(Boolean);
}
