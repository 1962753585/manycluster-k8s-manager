import {
  DeleteOutlined,
  EditOutlined,
  EyeOutlined,
  PlusOutlined
} from "@ant-design/icons";
import { Button, Card, Flex, Space, Table, Tag, Typography } from "antd";
import { useEffect, useMemo, useState } from "react";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import { useAsyncAction } from "../../../hooks/useAsyncAction";
import { useScopedSearch } from "../../../hooks/useScopedSearch";
import {
  namespaceService,
  type NamespaceSummary
} from "../../../services/namespace-service";
import { useAppContextStore } from "../../../store/app-context";
import { DeleteNamespaceModal } from "../components/DeleteNamespaceModal";
import { NamespaceFormDrawer } from "../components/NamespaceFormDrawer";

type NamespaceListPageProps = {
  onOpenOverview: (namespace: string) => void;
};

export function NamespaceListPage({ onOpenOverview }: NamespaceListPageProps) {
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const contextRefreshToken = useAppContextStore(
    (state) => state.contextRefreshToken
  );
  const setNamespace = useAppContextStore((state) => state.setNamespace);
  const { busy, run } = useAsyncAction();
  const { searchTerm, normalizedSearchTerm, setSearchTerm } =
    useScopedSearch("namespaces");

  const [items, setItems] = useState<NamespaceSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string>();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<NamespaceSummary>();
  const [deleteTarget, setDeleteTarget] = useState<NamespaceSummary>();

  const loadNamespaces = async () => {
    if (!activeClusterId) {
      setItems([]);
      return;
    }

    setLoading(true);
    try {
      const namespaces = await namespaceService.listNamespaces(activeClusterId);
      setItems(namespaces);
      setError(undefined);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "加载命名空间失败"
      );
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadNamespaces();
  }, [activeClusterId, contextRefreshToken]);

  const filtered = useMemo(() => {
    return items.filter((item) =>
      [item.name, ...Object.keys(item.labels), ...Object.keys(item.annotations)]
        .join(" ")
        .toLowerCase()
        .includes(normalizedSearchTerm)
    );
  }, [items, normalizedSearchTerm]);

  const submitForm = async (values: {
    name: string;
    labels: Record<string, string>;
    annotations: Record<string, string>;
  }) => {
    if (!activeClusterId) {
      return;
    }

    setSaving(true);
    try {
      if (editing) {
        await run(
          () =>
            namespaceService.updateNamespace(activeClusterId, editing.name, {
              labels: values.labels,
              annotations: values.annotations
            }),
          {
            successTitle: "命名空间信息已更新",
            successDescription: editing.name,
            refreshOnSuccess: true
          }
        );
      } else {
        await run(
          () => namespaceService.createNamespace(activeClusterId, values),
          {
            successTitle: "命名空间已创建",
            successDescription: values.name,
            refreshOnSuccess: true
          }
        );
      }
      setFormOpen(false);
      setEditing(undefined);
      await loadNamespaces();
    } catch {
      // Feedback is handled by the shared async hook.
    } finally {
      setSaving(false);
    }
  };

  const confirmDelete = async () => {
    if (!activeClusterId || !deleteTarget) {
      return;
    }

    setSaving(true);
    try {
      await run(
        () =>
          namespaceService.deleteNamespace(activeClusterId, deleteTarget.name),
        {
          successTitle: "命名空间已删除",
          successDescription: deleteTarget.name,
          refreshOnSuccess: true
        }
      );
      setDeleteTarget(undefined);
      await loadNamespaces();
    } catch {
      // Feedback is handled by the shared async hook.
    } finally {
      setSaving(false);
    }
  };

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center">
        <div>
          <Typography.Title level={3} style={{ marginBottom: 4 }}>
            命名空间
          </Typography.Title>
          <Typography.Text type="secondary">
            在变更或删除前先查看命名空间资源上下文。
          </Typography.Text>
        </div>
        <Space>
          <ResourceSearchBar
            placeholder="搜索命名空间、标签或注解"
            value={searchTerm}
            onChange={setSearchTerm}
            resultCount={filtered.length}
            scopeLabel="命名空间"
          />
          <Button
            type="primary"
            icon={<PlusOutlined />}
            disabled={!activeClusterId}
            onClick={() => setFormOpen(true)}
          >
            创建命名空间
          </Button>
        </Space>
      </Flex>

      {!activeClusterId ? (
        <Card>
          <Typography.Text type="secondary">
            请先选择一个集群，再管理命名空间。
          </Typography.Text>
        </Card>
      ) : (
        <AsyncFeedback
          loading={loading}
          busy={busy}
          error={error}
          onRetry={() => void loadNamespaces()}
          empty={filtered.length === 0}
          emptyDescription="当前搜索条件下没有匹配的命名空间。"
        >
          <Card>
            <Table
              rowKey="name"
              pagination={false}
              dataSource={filtered}
              columns={[
                { title: "名称", dataIndex: "name" },
                {
                  title: "状态",
                  render: (_, record: NamespaceSummary) => (
                    <Tag
                      color={record.status === "Active" ? "green" : "orange"}
                    >
                      {record.status}
                    </Tag>
                  )
                },
                { title: "Pod 数", dataIndex: "podCount" },
                { title: "Service 数", dataIndex: "serviceCount" },
                { title: "ConfigMaps", dataIndex: "configMapCount" },
                {
                  title: "操作",
                  render: (_, record: NamespaceSummary) => (
                    <Space wrap>
                      <Button
                        icon={<EyeOutlined />}
                        onClick={() => {
                          setNamespace(record.name);
                          onOpenOverview(record.name);
                        }}
                      >
                        概览
                      </Button>
                      <Button
                        icon={<EditOutlined />}
                        onClick={() => {
                          setEditing(record);
                          setFormOpen(true);
                        }}
                      >
                        编辑
                      </Button>
                      <Button
                        danger
                        icon={<DeleteOutlined />}
                        loading={busy}
                        onClick={() => setDeleteTarget(record)}
                      >
                        删除
                      </Button>
                    </Space>
                  )
                }
              ]}
            />
          </Card>
        </AsyncFeedback>
      )}

      <NamespaceFormDrawer
        open={formOpen}
        loading={saving}
        initialValues={
          editing
            ? {
                name: editing.name,
                labels: editing.labels,
                annotations: editing.annotations
              }
            : undefined
        }
        onClose={() => {
          setFormOpen(false);
          setEditing(undefined);
        }}
        onSubmit={submitForm}
      />

      <DeleteNamespaceModal
        open={Boolean(deleteTarget)}
        clusterId={activeClusterId}
        namespace={deleteTarget?.name}
        loading={saving}
        onCancel={() => setDeleteTarget(undefined)}
        onConfirm={confirmDelete}
      />
    </Space>
  );
}
