import { useEffect, useMemo, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, Space, Table, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import {
  resourceService,
  type PVCDetail,
  type PVCPayload,
  type PVCResource
} from "../../../services/resource-service";
import {
  DeleteResourceModal,
  PVCFormDrawer,
  useDeleteDescription
} from "../components/ResourceCrudModals";
import { ExportYamlButton } from "../../yaml-center/components/ExportYamlButton";

type PvcPagesProps = {
  clusterId?: string;
  namespace?: string;
  searchTerm: string;
  onSearchTermChange: (value: string) => void;
  onFeedback: (status: "success" | "error", title: string, description?: string) => void;
};

export function PvcPages(props: PvcPagesProps) {
  const { clusterId, namespace, searchTerm, onSearchTermChange, onFeedback } = props;
  const [items, setItems] = useState<PVCResource[]>([]);
  const [selected, setSelected] = useState<PVCDetail>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    void loadPVCs();
  }, [clusterId, namespace]);

  const filtered = useMemo(
    () =>
      items.filter((item) =>
        [item.name, item.namespace, item.status, item.capacity, item.storageClass]
          .join(" ")
          .toLowerCase()
          .includes(searchTerm.toLowerCase())
      ),
    [items, searchTerm]
  );

  const deleteDescription = useDeleteDescription("PersistentVolumeClaim", selected?.name);

  const columns: ColumnsType<PVCResource> = [
    { title: "Name", dataIndex: "name" },
    { title: "Status", dataIndex: "status" },
    { title: "Capacity", dataIndex: "capacity" },
    { title: "Storage Class", dataIndex: "storageClass" },
    {
      title: "Mounted Pods",
      render: (_, record) => record.mountedPods.join(", ") || "-"
    },
    { title: "Created", dataIndex: "createdAt" },
    {
      title: "Action",
      render: (_, record) => <Button onClick={() => void openDetail(record.name)}>Details</Button>
    }
  ];

  async function loadPVCs() {
    setLoading(true);
    try {
      const nextItems = await resourceService.listPVCs(clusterId, namespace);
      setItems(nextItems);
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load PVCs");
    } finally {
      setLoading(false);
    }
  }

  async function openDetail(name: string) {
    if (!clusterId || !namespace) {
      return;
    }
    setBusy(true);
    try {
      const detail = await resourceService.getPVC(clusterId, namespace, name);
      setSelected(detail);
    } catch (err) {
      onFeedback("error", "Failed to load PVC detail", err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  async function handleCreate(payload: PVCPayload) {
    if (!clusterId) {
      return;
    }
    setBusy(true);
    try {
      const detail = await resourceService.createPVC(clusterId, payload);
      setDrawerOpen(false);
      setSelected(detail);
      await loadPVCs();
      onFeedback("success", `Created PVC ${detail.name}`);
    } catch (err) {
      onFeedback("error", "Failed to create PVC", err instanceof Error ? err.message : undefined);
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
      await resourceService.deletePVC(clusterId, namespace, selected.name);
      setDeleteOpen(false);
      setSelected(undefined);
      await loadPVCs();
      onFeedback("success", `Deleted PVC ${selected.name}`);
    } catch (err) {
      onFeedback("error", "Failed to delete PVC", err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={4} style={{ marginBottom: 4 }}>
            PersistentVolumeClaims
          </Typography.Title>
          <Typography.Text type="secondary">
            Track capacity, storage class, and the Pods currently bound to each claim.
          </Typography.Text>
        </div>
        <Space>
          <ResourceSearchBar
            placeholder="Search PVCs"
            value={searchTerm}
            onChange={onSearchTermChange}
            width={260}
          />
          <Button onClick={() => void loadPVCs()} loading={loading}>
            Refresh
          </Button>
          <Button type="primary" onClick={() => setDrawerOpen(true)} disabled={!clusterId || !namespace}>
            Create PVC
          </Button>
        </Space>
      </Flex>

      <AsyncFeedback loading={loading} error={error}>
        <Card>
          <Table rowKey="name" columns={columns} dataSource={filtered} pagination={false} />
        </Card>
      </AsyncFeedback>

      <Drawer
        title={selected ? `PVC ${selected.name}` : "PVC detail"}
        width={760}
        open={Boolean(selected)}
        onClose={() => setSelected(undefined)}
      >
        {selected ? (
          <Space direction="vertical" size="large" style={{ width: "100%" }}>
            <Space>
              <ExportYamlButton
                size="middle"
                clusterId={clusterId}
                namespace={selected.namespace}
                kind="PersistentVolumeClaim"
                name={selected.name}
              />
              <Button danger onClick={() => setDeleteOpen(true)}>
                Delete
              </Button>
            </Space>
            <Descriptions bordered column={2}>
              <Descriptions.Item label="Namespace">{selected.namespace}</Descriptions.Item>
              <Descriptions.Item label="Status">{selected.status}</Descriptions.Item>
              <Descriptions.Item label="Capacity">{selected.capacity}</Descriptions.Item>
              <Descriptions.Item label="Storage Class">{selected.storageClass}</Descriptions.Item>
              <Descriptions.Item label="Volume Name">{selected.volumeName ?? "-"}</Descriptions.Item>
              <Descriptions.Item label="Created">{selected.createdAt}</Descriptions.Item>
              <Descriptions.Item label="Access Modes" span={2}>
                {selected.accessModes.join(", ") || "-"}
              </Descriptions.Item>
            </Descriptions>

            <Card size="small" title="Bound Pods">
              <Table
                rowKey="name"
                pagination={false}
                dataSource={selected.boundPods}
                columns={[
                  { title: "Pod", dataIndex: "name" },
                  { title: "Node", dataIndex: "node" },
                  { title: "Status", dataIndex: "status" }
                ]}
              />
            </Card>
          </Space>
        ) : null}
      </Drawer>

      <PVCFormDrawer
        open={drawerOpen}
        namespace={namespace}
        busy={busy}
        onClose={() => setDrawerOpen(false)}
        onSubmit={handleCreate}
      />
      <DeleteResourceModal
        open={deleteOpen}
        busy={busy}
        title={`Delete PVC ${selected?.name ?? ""}`}
        description={deleteDescription}
        onCancel={() => setDeleteOpen(false)}
        onConfirm={() => void handleDelete()}
      />
    </Space>
  );
}
