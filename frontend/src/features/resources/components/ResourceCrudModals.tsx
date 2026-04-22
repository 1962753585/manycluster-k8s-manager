import { MinusCircleOutlined, PlusOutlined } from "@ant-design/icons";
import {
  Button,
  Drawer,
  Form,
  Input,
  InputNumber,
  Modal,
  Select,
  Space,
  Typography
} from "antd";
import { useEffect, useMemo } from "react";

import type {
  ConfigDetail,
  ConfigKind,
  ConfigMapPayload,
  PVCDetail,
  PVCPayload,
  SecretPayload,
  ServiceDetail,
  ServicePayload
} from "../../../services/resource-service";

type MetadataEntry = { key: string; value: string };
type ServicePortFormEntry = {
  name?: string;
  protocol?: string;
  port?: number;
  targetPort?: number;
  nodePort?: number;
};

type ServiceFormValues = {
  name: string;
  namespace: string;
  type: string;
  selectorEntries: MetadataEntry[];
  labelEntries: MetadataEntry[];
  annotationEntries: MetadataEntry[];
  ports: ServicePortFormEntry[];
};

type ConfigFormValues = {
  name: string;
  namespace: string;
  type?: string;
  labelEntries: MetadataEntry[];
  annotationEntries: MetadataEntry[];
  dataEntries: MetadataEntry[];
  rawText: string;
  editorMode: "keyValue" | "text";
};

type PVCFormValues = {
  name: string;
  namespace: string;
  storageClassName?: string;
  accessModes: string[];
  requestedStorage: string;
  labelEntries: MetadataEntry[];
  annotationEntries: MetadataEntry[];
};

type DeleteResourceModalProps = {
  open: boolean;
  busy?: boolean;
  title: string;
  description: string;
  onCancel: () => void;
  onConfirm: () => void;
};

type ServiceFormDrawerProps = {
  open: boolean;
  namespace?: string;
  busy?: boolean;
  initialValue?: ServiceDetail;
  onClose: () => void;
  onSubmit: (payload: ServicePayload, existingName?: string) => void;
};

type ConfigResourceDrawerProps = {
  open: boolean;
  kind: ConfigKind;
  namespace?: string;
  busy?: boolean;
  initialValue?: ConfigDetail;
  onClose: () => void;
  onSubmit: (payload: ConfigMapPayload | SecretPayload) => void;
};

type PVCFormDrawerProps = {
  open: boolean;
  namespace?: string;
  busy?: boolean;
  initialValue?: PVCDetail;
  onClose: () => void;
  onSubmit: (payload: PVCPayload) => void;
};

const accessModeOptions = ["ReadWriteOnce", "ReadOnlyMany", "ReadWriteMany", "ReadWriteOncePod"];

export function DeleteResourceModal(props: DeleteResourceModalProps) {
  const { open, busy, title, description, onCancel, onConfirm } = props;

  return (
    <Modal
      title={title}
      open={open}
      okText="Delete"
      okButtonProps={{ danger: true, loading: busy }}
      cancelButtonProps={{ disabled: busy }}
      onCancel={onCancel}
      onOk={onConfirm}
    >
      <Typography.Paragraph style={{ marginBottom: 0 }}>{description}</Typography.Paragraph>
    </Modal>
  );
}

export function ServiceFormDrawer(props: ServiceFormDrawerProps) {
  const { open, namespace, busy, initialValue, onClose, onSubmit } = props;
  const [form] = Form.useForm<ServiceFormValues>();

  useEffect(() => {
    form.setFieldsValue(serviceToFormValues(initialValue, namespace));
  }, [form, initialValue, namespace, open]);

  return (
    <Drawer
      title={initialValue ? `Edit Service ${initialValue.name}` : "Create Service"}
      width={720}
      open={open}
      destroyOnClose
      onClose={onClose}
      extra={
        <Space>
          <Button onClick={onClose} disabled={busy}>
            Cancel
          </Button>
          <Button
            type="primary"
            loading={busy}
            onClick={() => {
              void form.validateFields().then((values) => {
                onSubmit(buildServicePayload(values), initialValue?.name);
              });
            }}
          >
            Save
          </Button>
        </Space>
      }
    >
      <Form layout="vertical" form={form}>
        <Form.Item name="name" label="Name" rules={[{ required: true }]}>
          <Input disabled={Boolean(initialValue)} />
        </Form.Item>
        <Form.Item name="namespace" label="Namespace" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item name="type" label="Service Type" rules={[{ required: true }]}>
          <Select
            options={[
              { label: "ClusterIP", value: "ClusterIP" },
              { label: "NodePort", value: "NodePort" },
              { label: "LoadBalancer", value: "LoadBalancer" },
              { label: "ExternalName", value: "ExternalName" }
            ]}
          />
        </Form.Item>
        <MetadataList name="selectorEntries" label="Selector" />
        <MetadataList name="labelEntries" label="Labels" />
        <MetadataList name="annotationEntries" label="Annotations" />
        <Form.List name="ports">
          {(fields, { add, remove }) => (
            <Form.Item label="Ports">
              <Space direction="vertical" style={{ width: "100%" }} size="middle">
                {fields.map((field) => (
                  <Space key={field.key} align="start" wrap>
                    <Form.Item name={[field.name, "name"]} style={{ width: 120 }}>
                      <Input placeholder="Name" />
                    </Form.Item>
                    <Form.Item name={[field.name, "protocol"]} style={{ width: 120 }}>
                      <Select
                        options={[
                          { label: "TCP", value: "TCP" },
                          { label: "UDP", value: "UDP" }
                        ]}
                      />
                    </Form.Item>
                    <Form.Item
                      name={[field.name, "port"]}
                      rules={[{ required: true, message: "Port required" }]}
                      style={{ width: 120 }}
                    >
                      <InputNumber min={1} max={65535} style={{ width: "100%" }} placeholder="Port" />
                    </Form.Item>
                    <Form.Item
                      name={[field.name, "targetPort"]}
                      rules={[{ required: true, message: "Target port required" }]}
                      style={{ width: 140 }}
                    >
                      <InputNumber min={1} max={65535} style={{ width: "100%" }} placeholder="Target Port" />
                    </Form.Item>
                    <Form.Item name={[field.name, "nodePort"]} style={{ width: 140 }}>
                      <InputNumber min={30000} max={32767} style={{ width: "100%" }} placeholder="NodePort" />
                    </Form.Item>
                    <Button icon={<MinusCircleOutlined />} onClick={() => remove(field.name)} />
                  </Space>
                ))}
                <Button icon={<PlusOutlined />} onClick={() => add({ protocol: "TCP" })}>
                  Add Port
                </Button>
              </Space>
            </Form.Item>
          )}
        </Form.List>
      </Form>
    </Drawer>
  );
}

export function ConfigResourceDrawer(props: ConfigResourceDrawerProps) {
  const { open, kind, namespace, busy, initialValue, onClose, onSubmit } = props;
  const [form] = Form.useForm<ConfigFormValues>();

  useEffect(() => {
    form.setFieldsValue(configToFormValues(initialValue, kind, namespace));
  }, [form, initialValue, kind, namespace, open]);

  const currentMode = Form.useWatch("editorMode", form) ?? "keyValue";

  return (
    <Drawer
      title={initialValue ? `Edit ${kind} ${initialValue.name}` : `Create ${kind}`}
      width={760}
      open={open}
      destroyOnClose
      onClose={onClose}
      extra={
        <Space>
          <Button onClick={onClose} disabled={busy}>
            Cancel
          </Button>
          <Button
            type="primary"
            loading={busy}
            onClick={() => {
              void form.validateFields().then((values) => {
                onSubmit(buildConfigPayload(values, kind));
              });
            }}
          >
            Save
          </Button>
        </Space>
      }
    >
      <Form layout="vertical" form={form}>
        <Form.Item name="name" label="Name" rules={[{ required: true }]}>
          <Input disabled={Boolean(initialValue)} />
        </Form.Item>
        <Form.Item name="namespace" label="Namespace" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        {kind === "Secret" ? (
          <Form.Item name="type" label="Secret Type" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
        ) : null}
        <MetadataList name="labelEntries" label="Labels" />
        <MetadataList name="annotationEntries" label="Annotations" />
        <Form.Item name="editorMode" label="Edit Mode">
          <Select
            options={[
              { label: "Key-Value", value: "keyValue" },
              { label: "Text", value: "text" }
            ]}
          />
        </Form.Item>
        {currentMode === "keyValue" ? (
          <MetadataList
            name="dataEntries"
            label={kind === "Secret" ? "Secret Data" : "Config Data"}
            keyPlaceholder="Key"
            valuePlaceholder={kind === "Secret" ? "Secret value" : "Value"}
          />
        ) : (
          <Form.Item
            name="rawText"
            label={kind === "Secret" ? "Text Editor" : "YAML-like Text"}
            extra="One key-value pair per line, format: key: value"
            rules={[{ validator: (_, value) => validateKeyValueText(value) }]}
          >
            <Input.TextArea autoSize={{ minRows: 12, maxRows: 18 }} />
          </Form.Item>
        )}
      </Form>
    </Drawer>
  );
}

export function PVCFormDrawer(props: PVCFormDrawerProps) {
  const { open, namespace, busy, initialValue, onClose, onSubmit } = props;
  const [form] = Form.useForm<PVCFormValues>();

  useEffect(() => {
    form.setFieldsValue(pvcToFormValues(initialValue, namespace));
  }, [form, initialValue, namespace, open]);

  return (
    <Drawer
      title={initialValue ? `Edit PVC ${initialValue.name}` : "Create PVC"}
      width={680}
      open={open}
      destroyOnClose
      onClose={onClose}
      extra={
        <Space>
          <Button onClick={onClose} disabled={busy}>
            Cancel
          </Button>
          <Button
            type="primary"
            loading={busy}
            onClick={() => {
              void form.validateFields().then((values) => {
                onSubmit(buildPVCPayload(values));
              });
            }}
          >
            Save
          </Button>
        </Space>
      }
    >
      <Form layout="vertical" form={form}>
        <Form.Item name="name" label="Name" rules={[{ required: true }]}>
          <Input disabled={Boolean(initialValue)} />
        </Form.Item>
        <Form.Item name="namespace" label="Namespace" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item name="storageClassName" label="Storage Class">
          <Input />
        </Form.Item>
        <Form.Item name="accessModes" label="Access Modes" rules={[{ required: true }]}>
          <Select mode="multiple" options={accessModeOptions.map((value) => ({ label: value, value }))} />
        </Form.Item>
        <Form.Item name="requestedStorage" label="Requested Storage" rules={[{ required: true }]}>
          <Input placeholder="10Gi" />
        </Form.Item>
        <MetadataList name="labelEntries" label="Labels" />
        <MetadataList name="annotationEntries" label="Annotations" />
      </Form>
    </Drawer>
  );
}

type MetadataListProps = {
  name: string;
  label: string;
  keyPlaceholder?: string;
  valuePlaceholder?: string;
};

function MetadataList(props: MetadataListProps) {
  const {
    name,
    label,
    keyPlaceholder = "Key",
    valuePlaceholder = "Value"
  } = props;

  return (
    <Form.List name={name}>
      {(fields, { add, remove }) => (
        <Form.Item label={label}>
          <Space direction="vertical" style={{ width: "100%" }} size="small">
            {fields.map((field) => (
              <Space key={field.key} align="start" wrap>
                <Form.Item
                  name={[field.name, "key"]}
                  rules={[{ required: true, message: "Key required" }]}
                  style={{ width: 220, marginBottom: 0 }}
                >
                  <Input placeholder={keyPlaceholder} />
                </Form.Item>
                <Form.Item
                  name={[field.name, "value"]}
                  rules={[{ required: true, message: "Value required" }]}
                  style={{ width: 280, marginBottom: 0 }}
                >
                  <Input placeholder={valuePlaceholder} />
                </Form.Item>
                <Button icon={<MinusCircleOutlined />} onClick={() => remove(field.name)} />
              </Space>
            ))}
            <Button icon={<PlusOutlined />} onClick={() => add()}>
              Add {label}
            </Button>
          </Space>
        </Form.Item>
      )}
    </Form.List>
  );
}

function serviceToFormValues(initialValue?: ServiceDetail, namespace?: string): ServiceFormValues {
  return {
    name: initialValue?.name ?? "",
    namespace: initialValue?.namespace ?? namespace ?? "",
    type: initialValue?.type ?? "ClusterIP",
    selectorEntries: recordToEntries(initialValue?.selector),
    labelEntries: recordToEntries(initialValue?.labels),
    annotationEntries: recordToEntries(initialValue?.annotations),
    ports:
      initialValue?.portsSpec.map((port) => ({
        name: port.name,
        protocol: port.protocol,
        port: port.port,
        targetPort: port.targetPort,
        nodePort: port.nodePort
      })) ?? [{ protocol: "TCP", port: 80, targetPort: 80 }]
  };
}

function configToFormValues(initialValue: ConfigDetail | undefined, kind: ConfigKind, namespace?: string): ConfigFormValues {
  const data = initialValue?.data ?? {};
  const rawText = recordToText(data);
  return {
    name: initialValue?.name ?? "",
    namespace: initialValue?.namespace ?? namespace ?? "",
    type: kind === "Secret" ? initialValue?.type ?? "Opaque" : undefined,
    labelEntries: recordToEntries(initialValue?.labels),
    annotationEntries: recordToEntries(initialValue?.annotations),
    dataEntries: recordToEntries(data),
    rawText,
    editorMode: "keyValue"
  };
}

function pvcToFormValues(initialValue?: PVCDetail, namespace?: string): PVCFormValues {
  return {
    name: initialValue?.name ?? "",
    namespace: initialValue?.namespace ?? namespace ?? "",
    storageClassName: initialValue?.storageClass ?? "",
    accessModes: initialValue?.accessModes ?? ["ReadWriteOnce"],
    requestedStorage: initialValue?.capacity ?? "",
    labelEntries: [],
    annotationEntries: []
  };
}

function buildServicePayload(values: ServiceFormValues): ServicePayload {
  return {
    name: values.name.trim(),
    namespace: values.namespace.trim(),
    type: values.type,
    selector: entriesToRecord(values.selectorEntries),
    labels: entriesToRecord(values.labelEntries),
    annotations: entriesToRecord(values.annotationEntries),
    ports: values.ports
      .filter((port) => port.port && port.targetPort)
      .map((port) => ({
        name: port.name?.trim() || undefined,
        protocol: port.protocol || "TCP",
        port: Number(port.port),
        targetPort: Number(port.targetPort),
        nodePort: port.nodePort ? Number(port.nodePort) : undefined
      }))
  };
}

function buildConfigPayload(values: ConfigFormValues, kind: ConfigKind): ConfigMapPayload | SecretPayload {
  const data = values.editorMode === "text" ? textToRecord(values.rawText) : entriesToRecord(values.dataEntries);
  if (kind === "Secret") {
    return {
      name: values.name.trim(),
      namespace: values.namespace.trim(),
      type: values.type || "Opaque",
      labels: entriesToRecord(values.labelEntries),
      annotations: entriesToRecord(values.annotationEntries),
      stringData: data
    };
  }

  return {
    name: values.name.trim(),
    namespace: values.namespace.trim(),
    labels: entriesToRecord(values.labelEntries),
    annotations: entriesToRecord(values.annotationEntries),
    data,
    binaryData: {}
  };
}

function buildPVCPayload(values: PVCFormValues): PVCPayload {
  return {
    name: values.name.trim(),
    namespace: values.namespace.trim(),
    storageClassName: values.storageClassName?.trim() || undefined,
    accessModes: values.accessModes,
    requestedStorage: values.requestedStorage.trim(),
    labels: entriesToRecord(values.labelEntries),
    annotations: entriesToRecord(values.annotationEntries)
  };
}

function recordToEntries(record?: Record<string, string>): MetadataEntry[] {
  return Object.entries(record ?? {}).map(([key, value]) => ({ key, value }));
}

function entriesToRecord(entries?: MetadataEntry[]): Record<string, string> {
  return (entries ?? []).reduce<Record<string, string>>((accumulator, entry) => {
    const key = entry.key?.trim();
    if (!key) {
      return accumulator;
    }
    accumulator[key] = entry.value ?? "";
    return accumulator;
  }, {});
}

function recordToText(record: Record<string, string>): string {
  return Object.entries(record)
    .map(([key, value]) => `${key}: ${value}`)
    .join("\n");
}

function textToRecord(value: string): Record<string, string> {
  return value
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .reduce<Record<string, string>>((accumulator, line) => {
      const separatorIndex = line.indexOf(":");
      if (separatorIndex === -1) {
        return accumulator;
      }
      const key = line.slice(0, separatorIndex).trim();
      const rawValue = line.slice(separatorIndex + 1).trim();
      if (key) {
        accumulator[key] = rawValue;
      }
      return accumulator;
    }, {});
}

function validateKeyValueText(value?: string) {
  const lines = (value ?? "")
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);

  const invalidLine = lines.find((line) => !line.includes(":"));
  if (invalidLine) {
    return Promise.reject(new Error(`Invalid line: ${invalidLine}`));
  }
  return Promise.resolve();
}

export function useDeleteDescription(resourceType: string, resourceName?: string) {
  return useMemo(
    () =>
      resourceName
        ? `Confirm deletion for ${resourceType} ${resourceName}. This only affects the selected cluster and namespace.`
        : "",
    [resourceName, resourceType]
  );
}
