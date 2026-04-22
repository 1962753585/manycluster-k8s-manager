import { useEffect, useMemo, useState } from "react";
import { Button, Card, Descriptions, Drawer, Flex, Space, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import {
  resourceService,
  type ServiceDetail,
  type ServicePayload,
  type ServiceResource
} from "../../../services/resource-service";
import {
  DeleteResourceModal,
  ServiceFormDrawer,
  useDeleteDescription
} from "../components/ResourceCrudModals";
import { ExportYamlButton } from "../../yaml-center/components/ExportYamlButton";

type ServicePagesProps = {
  clusterId?: string;
  namespace?: string;
  searchTerm: string;
  onSearchTermChange: (value: string) => void;
  onFeedback: (status: "success" | "error", title: string, description?: string) => void;
};

export function ServicePages(props: ServicePagesProps) {
  const { clusterId, namespace, searchTerm, onSearchTermChange, onFeedback } = props;
  const [items, setItems] = useState<ServiceResource[]>([]);
  const [selected, setSelected] = useState<ServiceDetail>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    void loadServices();
  }, [clusterId, namespace]);

  const filtered = useMemo(
    () =>
      items.filter((item) =>
        [item.name, item.namespace, item.type, item.clusterIP, item.externalIP]
          .join(" ")
          .toLowerCase()
          .includes(searchTerm.toLowerCase())
      ),
    [items, searchTerm]
  );

  const deleteDescription = useDeleteDescription("Service", selected?.name);

  const columns: ColumnsType<ServiceResource> = [
    { title: "Name", dataIndex: "name" },
    { title: "Type", dataIndex: "type" },
    { title: "Cluster IP", dataIndex: "clusterIP" },
    { title: "External IP", dataIndex: "externalIP" },
    { title: "Ports", dataIndex: "ports" },
    { title: "Created", dataIndex: "createdAt" },
    {
      title: "Action",
      render: (_, record) => (
        <Space>
          <Button onClick={() => void openDetail(record.name)}>Details</Button>
          <Button
            onClick={() => {
              void openDetail(record.name, true);
            }}
          >
            Edit
          </Button>
        </Space>
      )
    }
  ];

  async function loadServices() {
    setLoading(true);
    try {
      const nextItems = await resourceService.listServices(clusterId, namespace);
      setItems(nextItems);
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load services");
    } finally {
      setLoading(false);
    }
  }

  async function openDetail(name: string, editImmediately = false) {
    if (!clusterId || !namespace) {
      return;
    }
    setBusy(true);
    try {
      const detail = await resourceService.getService(clusterId, namespace, name);
      setSelected(detail);
      if (editImmediately) {
        setDrawerOpen(true);
      }
    } catch (err) {
      onFeedback("error", "Failed to load Service detail", err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  async function handleSubmit(payload: ServicePayload, existingName?: string) {
    if (!clusterId) {
      return;
    }
    setBusy(true);
    try {
      const detail = await resourceService.upsertService(clusterId, payload, existingName);
      setDrawerOpen(false);
      setSelected(detail);
      await loadServices();
      onFeedback("success", `${existingName ? "Updated" : "Created"} Service ${detail.name}`);
    } catch (err) {
      onFeedback("error", "Failed to save Service", err instanceof Error ? err.message : undefined);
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
      await resourceService.deleteService(clusterId, namespace, selected.name);
      setDeleteOpen(false);
      setSelected(undefined);
      await loadServices();
      onFeedback("success", `Deleted Service ${selected.name}`);
    } catch (err) {
      onFeedback("error", "Failed to delete Service", err instanceof Error ? err.message : undefined);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={4} style={{ marginBottom: 4 }}>
            Services
          </Typography.Title>
          <Typography.Text type="secondary">
            Inspect selectors, endpoint targets, and manage Service definitions.
          </Typography.Text>
        </div>
        <Space>
          <ResourceSearchBar
            placeholder="Search Services"
            value={searchTerm}
            onChange={onSearchTermChange}
            width={280}
          />
          <Button onClick={() => void loadServices()} loading={loading}>
            Refresh
          </Button>
          <Button type="primary" onClick={() => setDrawerOpen(true)} disabled={!clusterId || !namespace}>
            Create Service
          </Button>
        </Space>
      </Flex>

      <AsyncFeedback loading={loading} error={error}>
        <Card>
          <Table rowKey="name" columns={columns} dataSource={filtered} pagination={false} />
        </Card>
      </AsyncFeedback>

      <Drawer
        title={selected ? `Service ${selected.name}` : "Service detail"}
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
                kind="Service"
                name={selected.name}
              />
              <Button onClick={() => setDrawerOpen(true)}>Edit</Button>
              <Button danger onClick={() => setDeleteOpen(true)}>
                Delete
              </Button>
            </Space>

            <Descriptions bordered column={2}>
              <Descriptions.Item label="Namespace">{selected.namespace}</Descriptions.Item>
              <Descriptions.Item label="Type">{selected.type}</Descriptions.Item>
              <Descriptions.Item label="Cluster IP">{selected.clusterIP}</Descriptions.Item>
              <Descriptions.Item label="External IP">{selected.externalIP}</Descriptions.Item>
              <Descriptions.Item label="Created">{selected.createdAt}</Descriptions.Item>
              <Descriptions.Item label="Ports">{selected.ports}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="Selector">
              <Space wrap>
                {Object.entries(selected.selector).length > 0
                  ? Object.entries(selected.selector).map(([key, value]) => (
                      <Tag key={key}>{`${key}=${value}`}</Tag>
                    ))
                  : <Typography.Text type="secondary">No selector</Typography.Text>}
              </Space>
            </Card>

            <Card size="small" title="Port Configuration">
              <Table
                rowKey={(record) => `${record.name ?? "port"}-${record.port}`}
                pagination={false}
                dataSource={selected.portsSpec}
                columns={[
                  { title: "Name", dataIndex: "name" },
                  { title: "Protocol", dataIndex: "protocol" },
                  { title: "Port", dataIndex: "port" },
                  { title: "Target Port", dataIndex: "targetPort" },
                  { title: "NodePort", dataIndex: "nodePort" }
                ]}
              />
            </Card>

            <Card size="small" title="Endpoints">
              <Table
                rowKey={(record) => `${record.ip}-${record.targetRef?.name ?? "endpoint"}`}
                pagination={false}
                dataSource={selected.endpoints}
                columns={[
                  { title: "IP", dataIndex: "ip" },
                  { title: "Node", dataIndex: "nodeName" },
                  {
                    title: "Target",
                    render: (_, record) =>
                      record.targetRef ? `${record.targetRef.kind}/${record.targetRef.name}` : "-"
                  }
                ]}
              />
            </Card>
          </Space>
        ) : null}
      </Drawer>

      <ServiceFormDrawer
        open={drawerOpen}
        namespace={namespace}
        busy={busy}
        initialValue={selected}
        onClose={() => setDrawerOpen(false)}
        onSubmit={handleSubmit}
      />
      <DeleteResourceModal
        open={deleteOpen}
        busy={busy}
        title={`Delete Service ${selected?.name ?? ""}`}
        description={deleteDescription}
        onCancel={() => setDeleteOpen(false)}
        onConfirm={() => void handleDelete()}
      />
    </Space>
  );
}
