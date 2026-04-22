import { useEffect, useMemo, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, Segmented, Space, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import {
  resourceService,
  type ConfigDetail,
  type ConfigKind,
  type ConfigMapPayload,
  type ConfigResource,
  type SecretPayload
} from "../../../services/resource-service";
import {
  ConfigResourceDrawer,
  DeleteResourceModal,
  useDeleteDescription
} from "../components/ResourceCrudModals";
import { SecretRevealPanel } from "../components/SecretRevealPanel";
import { ExportYamlButton } from "../../yaml-center/components/ExportYamlButton";
import { yamlService } from "../../../services/yaml-service";
import { YamlResourceEditorModal } from "../../../components/yaml/YamlResourceEditorModal";

type ConfigResourcePagesProps = {
  clusterId?: string;
  namespace?: string;
  searchTerm: string;
  onSearchTermChange: (value: string) => void;
  onFeedback: (status: "success" | "error", title: string, description?: string) => void;
};

export function ConfigResourcePages(props: ConfigResourcePagesProps) {
  const { clusterId, namespace, searchTerm, onSearchTermChange, onFeedback } = props;
  const [items, setItems] = useState<ConfigResource[]>([]);
  const [selected, setSelected] = useState<ConfigDetail>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const [activeKind, setActiveKind] = useState<ConfigKind>("ConfigMap");
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [revealed, setRevealed] = useState(false);
  const [yamlOpen, setYamlOpen] = useState(false);
  const [yamlLoading, setYamlLoading] = useState(false);
  const [yamlContent, setYamlContent] = useState("");

  useEffect(() => {
    void loadConfigs();
  }, [clusterId, namespace]);

  const filtered = useMemo(
    () =>
      items.filter(
        (item) =>
          item.kind === activeKind &&
          [item.kind, item.name, item.namespace, item.type]
            .join(" ")
            .toLowerCase()
            .includes(searchTerm.toLowerCase())
      ),
    [activeKind, items, searchTerm]
  );

  const deleteDescription = useDeleteDescription(selected?.kind ?? activeKind, selected?.name);

  const columns: ColumnsType<ConfigResource> = [
    { title: "Name", dataIndex: "name" },
    { title: "Namespace", dataIndex: "namespace" },
    { title: "Keys", dataIndex: "keys" },
    {
      title: "Visibility",
      render: (_, record) => <Tag color={record.masked ? "orange" : "blue"}>{record.masked ? "Masked" : "Visible"}</Tag>
    },
    { title: "Type", dataIndex: "type" },
    { title: "Created", dataIndex: "createdAt" },
    {
      title: "Action",
      render: (_, record) => (
        <Space>
          <Button onClick={() => void openDetail(record.kind, record.name)}>Details</Button>
          <Button onClick={() => void openDetail(record.kind, record.name, true)}>Edit</Button>
        </Space>
      )
    }
  ];

  async function loadConfigs() {
    setLoading(true);
    try {
      const nextItems = await resourceService.listConfigs(clusterId, namespace);
      setItems(nextItems);
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load resources");
    } finally {
      setLoading(false);
    }
  }

  async function openDetail(kind: ConfigKind, name: string, editImmediately = false, reveal = false) {
    if (!clusterId || !namespace) {
      return;
    }
    setBusy(true);
    try {
      const detail = await resourceService.getConfig(clusterId, namespace, kind, name, reveal);
      setSelected(detail);
      setActiveKind(kind);
      setRevealed(reveal);
      if (editImmediately) {
        setDrawerOpen(true);
      }
    } catch (err) {
      onFeedback("error", `Failed to load ${kind}`, err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  async function handleSubmit(payload: ConfigMapPayload | SecretPayload) {
    if (!clusterId) {
      return;
    }
    setBusy(true);
    try {
      const detail =
        activeKind === "ConfigMap"
          ? await resourceService.upsertConfigMap(clusterId, payload as ConfigMapPayload)
          : await resourceService.upsertSecret(clusterId, payload as SecretPayload);
      setDrawerOpen(false);
      setSelected(detail);
      await loadConfigs();
      onFeedback("success", `${selected ? "Updated" : "Created"} ${activeKind} ${detail.name}`);
    } catch (err) {
      onFeedback("error", `Failed to save ${activeKind}`, err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  async function handleDelete() {
    if (!clusterId || !namespace || !selected) {
      return;
    }
    setBusy(true);
    try {
      if (selected.kind === "ConfigMap") {
        await resourceService.deleteConfigMap(clusterId, namespace, selected.name);
      } else {
        await resourceService.deleteSecret(clusterId, namespace, selected.name);
      }
      setDeleteOpen(false);
      setSelected(undefined);
      setRevealed(false);
      await loadConfigs();
      onFeedback("success", `Deleted ${selected.kind} ${selected.name}`);
    } catch (err) {
      onFeedback("error", `Failed to delete ${selected.kind}`, err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  async function toggleReveal() {
    if (!selected || selected.kind !== "Secret") {
      return;
    }
    await openDetail("Secret", selected.name, false, !revealed);
  }

  async function openYamlEditor() {
    if (!clusterId || !selected) {
      return;
    }

    setYamlOpen(true);
    setYamlLoading(true);
    try {
      const content = await yamlService.exportYaml(
        clusterId,
        selected.namespace,
        selected.kind,
        selected.name
      );
      setYamlContent(content);
    } catch (err) {
      setYamlOpen(false);
      onFeedback(
        "error",
        `Failed to export ${selected.kind} YAML`,
        err instanceof Error ? err.message : undefined
      );
    } finally {
      setYamlLoading(false);
    }
  }

  async function handleYamlApply() {
    if (!clusterId || !selected) {
      return;
    }

    setBusy(true);
    try {
      const result = await yamlService.applyYaml({
        clusterId,
        namespace: selected.namespace,
        yaml: yamlContent
      });
      await loadConfigs();
      await openDetail(selected.kind, selected.name, false, selected.kind === "Secret" ? revealed : false);
      setYamlOpen(false);
      onFeedback("success", `Updated ${selected.kind} YAML`, result.summary);
    } catch (err) {
      onFeedback(
        "error",
        `Failed to apply ${selected.kind} YAML`,
        err instanceof Error ? err.message : undefined
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={4} style={{ marginBottom: 4 }}>
            ConfigMaps and Secrets
          </Typography.Title>
          <Typography.Text type="secondary">
            Create, edit, inspect, delete, and reveal Secrets only inside the active detail view.
          </Typography.Text>
        </div>
        <Space>
          <Segmented
            options={["ConfigMap", "Secret"]}
            value={activeKind}
            onChange={(value) => setActiveKind(value as ConfigKind)}
          />
          <ResourceSearchBar
            placeholder="Search ConfigMaps or Secrets"
            value={searchTerm}
            onChange={onSearchTermChange}
            width={320}
          />
          <Button onClick={() => void loadConfigs()} loading={loading}>
            Refresh
          </Button>
          <Button
            type="primary"
            onClick={() => {
              setSelected(undefined);
              setDrawerOpen(true);
            }}
            disabled={!clusterId || !namespace}
          >
            Create {activeKind}
          </Button>
        </Space>
      </Flex>

      <AsyncFeedback loading={loading} error={error}>
        <Card>
          <Table
            rowKey={(record) => `${record.kind}-${record.name}`}
            columns={columns}
            dataSource={filtered}
            pagination={false}
          />
        </Card>
      </AsyncFeedback>

      <Drawer
        title={selected ? `${selected.kind} ${selected.name}` : "Detail"}
        width={780}
        open={Boolean(selected)}
        onClose={() => {
          setSelected(undefined);
          setRevealed(false);
        }}
      >
        {selected ? (
          <Space direction="vertical" size="large" style={{ width: "100%" }}>
            <Space>
              <ExportYamlButton
                size="middle"
                clusterId={clusterId}
                namespace={selected.namespace}
                kind={selected.kind}
                name={selected.name}
              />
              <Button onClick={() => void openYamlEditor()}>Edit YAML</Button>
              <Button onClick={() => setDrawerOpen(true)}>Edit</Button>
              <Button danger onClick={() => setDeleteOpen(true)}>
                Delete
              </Button>
            </Space>

            <Descriptions bordered column={2}>
              <Descriptions.Item label="Namespace">{selected.namespace}</Descriptions.Item>
              <Descriptions.Item label="Kind">{selected.kind}</Descriptions.Item>
              <Descriptions.Item label="Type">{selected.type ?? "-"}</Descriptions.Item>
              <Descriptions.Item label="Created">{selected.createdAt}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="Labels">
              <Space wrap>
                {Object.entries(selected.labels).length > 0
                  ? Object.entries(selected.labels).map(([key, value]) => <Tag key={key}>{`${key}=${value}`}</Tag>)
                  : <Typography.Text type="secondary">No labels</Typography.Text>}
              </Space>
            </Card>

            <Card size="small" title="Annotations">
              <Space wrap>
                {Object.entries(selected.annotations).length > 0
                  ? Object.entries(selected.annotations).map(([key, value]) => <Tag key={key}>{`${key}=${value}`}</Tag>)
                  : <Typography.Text type="secondary">No annotations</Typography.Text>}
              </Space>
            </Card>

            {selected.kind === "Secret" ? (
              <Card size="small" title="Secret Data">
                <SecretRevealPanel
                  secret={selected}
                  revealed={revealed}
                  busy={busy}
                  onToggle={() => void toggleReveal()}
                />
              </Card>
            ) : (
              <Card size="small" title="Config Data">
                <Descriptions bordered column={1} size="small">
                  {Object.entries(selected.data).map(([key, value]) => (
                    <Descriptions.Item key={key} label={key}>
                      <Typography.Text code copyable={{ text: value }}>
                        {value}
                      </Typography.Text>
                    </Descriptions.Item>
                  ))}
                </Descriptions>
              </Card>
            )}
          </Space>
        ) : null}
      </Drawer>

      <ConfigResourceDrawer
        open={drawerOpen}
        kind={selected?.kind ?? activeKind}
        namespace={namespace}
        busy={busy}
        initialValue={selected}
        onClose={() => setDrawerOpen(false)}
        onSubmit={handleSubmit}
      />
      <DeleteResourceModal
        open={deleteOpen}
        busy={busy}
        title={`Delete ${selected?.kind ?? activeKind} ${selected?.name ?? ""}`}
        description={deleteDescription}
        onCancel={() => setDeleteOpen(false)}
        onConfirm={() => void handleDelete()}
      />
      <YamlResourceEditorModal
        open={yamlOpen}
        title={selected ? `Edit YAML: ${selected.kind}/${selected.name}` : "Edit YAML"}
        description={selected ? `${selected.kind}/${selected.name}` : "资源 YAML"}
        value={yamlContent}
        busy={busy}
        loading={yamlLoading}
        onChange={setYamlContent}
        onFormat={() => setYamlContent(yamlService.formatYaml(yamlContent))}
        onCancel={() => setYamlOpen(false)}
        onSubmit={() => void handleYamlApply()}
      />
    </Space>
  );
}
