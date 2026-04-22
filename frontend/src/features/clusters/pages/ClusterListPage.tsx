import {
  EditOutlined,
  EyeOutlined,
  PauseCircleOutlined,
  PlusOutlined,
  ReloadOutlined,
  StopOutlined
} from "@ant-design/icons";
import {
  Button,
  Card,
  Flex,
  Space,
  Statistic,
  Table,
  Tag,
  Typography
} from "antd";
import { useEffect, useMemo, useState } from "react";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import { useAsyncAction } from "../../../hooks/useAsyncAction";
import { useScopedSearch } from "../../../hooks/useScopedSearch";
import {
  clusterService,
  type ClusterOverview,
  type ClusterSummary,
  type ClusterUpsertPayload
} from "../../../services/cluster-service";
import { useAppContextStore } from "../../../store/app-context";
import { ClusterActionModal } from "../components/ClusterActionModal";
import { ClusterOnboardForm } from "../components/ClusterOnboardForm";

type ClusterListPageProps = {
  onOpenOverview: (clusterId: string, overview: ClusterOverview) => void;
};

const statusColors: Record<ClusterSummary["status"], string> = {
  online: "green",
  offline: "red",
  disabled: "default"
};

export function ClusterListPage({ onOpenOverview }: ClusterListPageProps) {
  const contextRefreshToken = useAppContextStore(
    (state) => state.contextRefreshToken
  );
  const setCluster = useAppContextStore((state) => state.setCluster);
  const { busy, run } = useAsyncAction();
  const { searchTerm, normalizedSearchTerm, setSearchTerm } =
    useScopedSearch("clusters");

  const [clusters, setClusters] = useState<ClusterSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string>();
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<ClusterSummary>();
  const [actionTarget, setActionTarget] = useState<ClusterSummary>();
  const [action, setAction] = useState<"disable" | "delete">();

  const loadClusters = async () => {
    setLoading(true);
    try {
      const items = await clusterService.listClusters();
      setClusters(items);
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "加载集群列表失败");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadClusters();
  }, [contextRefreshToken]);

  const filtered = useMemo(() => {
    return clusters.filter((cluster) =>
      [cluster.alias, cluster.server, cluster.version, ...cluster.labels]
        .join(" ")
        .toLowerCase()
        .includes(normalizedSearchTerm)
    );
  }, [clusters, normalizedSearchTerm]);

  const totals = useMemo(
    () => ({
      online: clusters.filter((item) => item.status === "online").length,
      offline: clusters.filter((item) => item.status === "offline").length,
      disabled: clusters.filter((item) => item.status === "disabled").length
    }),
    [clusters]
  );

  const submitForm = async (payload: ClusterUpsertPayload) => {
    setSaving(true);
    try {
      if (editing) {
        await run(() => clusterService.updateCluster(editing.id, payload), {
          successTitle: "集群信息已更新",
          successDescription: editing.alias,
          refreshOnSuccess: true
        });
      } else {
        await run(() => clusterService.createCluster(payload), {
          successTitle: "集群接入成功",
          successDescription: payload.alias,
          refreshOnSuccess: true,
          resultTitle: "集群接入成功",
          resultDescription: (created) =>
            `${created.alias} 已注册到平台中。`,
          resultDetails: () =>
            "平台已完成连通性校验，并保存后续访问所需的凭据。"
        });
      }
      setFormOpen(false);
      setEditing(undefined);
      await loadClusters();
    } catch {
      // Feedback is handled by the shared async hook.
    } finally {
      setSaving(false);
    }
  };

  const runAction = async () => {
    if (!action || !actionTarget) {
      return;
    }
    setSaving(true);
    try {
      if (action === "disable") {
        await run(() => clusterService.toggleCluster(actionTarget.id, false), {
          successTitle: "集群已停用",
          successDescription: actionTarget.alias,
          refreshOnSuccess: true
        });
      } else {
        await run(() => clusterService.deleteCluster(actionTarget.id), {
          successTitle: "集群连接已删除",
          successDescription: actionTarget.alias,
          refreshOnSuccess: true
        });
      }
      setAction(undefined);
      setActionTarget(undefined);
      await loadClusters();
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
            集群
          </Typography.Title>
          <Typography.Text type="secondary">
            管理已连接的 Kubernetes 集群，不涉及真实集群生命周期。
          </Typography.Text>
        </div>
        <Space>
          <ResourceSearchBar
            placeholder="按别名、地址、版本或标签搜索"
            width={360}
            value={searchTerm}
            onChange={setSearchTerm}
            resultCount={filtered.length}
            scopeLabel="集群"
          />
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditing(undefined);
              setFormOpen(true);
            }}
          >
            新增集群
          </Button>
        </Space>
      </Flex>

      <Card>
        <Space size="large" wrap>
          <Statistic title="在线" value={totals.online} />
          <Statistic title="离线" value={totals.offline} />
          <Statistic title="已停用" value={totals.disabled} />
        </Space>
      </Card>

      <AsyncFeedback
        loading={loading}
        busy={busy}
        error={error}
        onRetry={() => void loadClusters()}
        empty={filtered.length === 0}
        emptyDescription="当前搜索条件下没有匹配的集群。"
      >
        <Card>
          <Table
            rowKey="id"
            dataSource={filtered}
            pagination={false}
            columns={[
              { title: "别名", dataIndex: "alias" },
              { title: "API Server", dataIndex: "server" },
              {
                title: "状态",
                render: (_, record: ClusterSummary) => (
                  <Tag color={statusColors[record.status]}>{record.status}</Tag>
                )
              },
              { title: "版本", dataIndex: "version" },
              { title: "节点数", dataIndex: "nodeCount" },
              { title: "命名空间数", dataIndex: "namespaceCount" },
              {
                title: "标签",
                render: (_, record: ClusterSummary) => (
                  <Space wrap>
                    {record.labels.length
                      ? record.labels.map((label) => (
                          <Tag key={label}>{label}</Tag>
                        ))
                      : "-"}
                  </Space>
                )
              },
              {
                title: "操作",
                render: (_, record: ClusterSummary) => (
                  <Space wrap>
                    <Button
                      icon={<EyeOutlined />}
                      onClick={() => {
                        setCluster(record.id, record.alias);
                        void run(
                          () => clusterService.getClusterOverview(record.id),
                          {
                            errorTitle: `加载 ${record.alias} 概览失败`
                          }
                        ).then((overview) =>
                          onOpenOverview(record.id, overview)
                        );
                      }}
                      loading={busy}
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
                      icon={<ReloadOutlined />}
                      loading={busy}
                      onClick={() =>
                        void run(
                          () => clusterService.recheckCluster(record.id),
                          {
                            successTitle: "集群已重新检测",
                            successDescription: record.alias,
                            refreshOnSuccess: true,
                            resultTitle: `集群检测结果：${record.alias}`,
                            resultDescription: (result) =>
                              `状态 ${result.status}，版本 ${result.version}，${result.nodeCount} 个节点，${result.namespaceCount} 个命名空间。`,
                            resultDetails: (result) =>
                              `最近检测时间：${result.lastCheckedAt || "未知"}。`
                          }
                        ).then(() => void loadClusters())
                      }
                    />
                    {record.status !== "disabled" ? (
                      <Button
                        icon={<PauseCircleOutlined />}
                        onClick={() => {
                          setAction("disable");
                          setActionTarget(record);
                        }}
                      >
                        停用
                      </Button>
                    ) : null}
                    <Button
                      danger
                      icon={<StopOutlined />}
                      onClick={() => {
                        setAction("delete");
                        setActionTarget(record);
                      }}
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

      <ClusterOnboardForm
        open={formOpen}
        loading={saving}
        initialValues={
          editing
            ? {
                alias: editing.alias,
                labels: editing.labels
              }
            : undefined
        }
        onClose={() => {
          setFormOpen(false);
          setEditing(undefined);
        }}
        onSubmit={submitForm}
      />

      <ClusterActionModal
        open={Boolean(action && actionTarget)}
        action={action ?? "disable"}
        cluster={actionTarget}
        loading={saving}
        onCancel={() => {
          setAction(undefined);
          setActionTarget(undefined);
        }}
        onConfirm={runAction}
      />
    </Space>
  );
}
