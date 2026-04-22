import { useEffect, useMemo, useState } from "react";
import { Button, Card, Flex, Segmented, Space, Table, Tag, Typography } from "antd";
import type { ColumnsType } from "antd/es/table";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { ResourceSearchBar } from "../../../components/tables/ResourceSearchBar";
import { useScopedSearch } from "../../../hooks/useScopedSearch";
import {
  workloadService,
  type WorkloadKind,
  type WorkloadSummary
} from "../../../services/workload-service";
import { useAppContextStore } from "../../../store/app-context";

type WorkloadListPageProps = {
  clusterId?: string;
  namespace?: string;
  busy?: boolean;
  onOpenWorkload: (workload: WorkloadSummary) => void;
};

type WorkloadStatusFilter = "全部" | "健康" | "告警" | "失败";
type WorkloadKindFilter = "全部" | WorkloadKind;

const kindOptions: WorkloadKindFilter[] = [
  "全部",
  "Deployment",
  "StatefulSet",
  "DaemonSet",
  "Job",
  "CronJob"
];

export function WorkloadListPage({
  clusterId,
  namespace,
  busy,
  onOpenWorkload
}: WorkloadListPageProps) {
  const [items, setItems] = useState<WorkloadSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();
  const [statusFilter, setStatusFilter] = useState<WorkloadStatusFilter>("全部");
  const [kindFilter, setKindFilter] = useState<WorkloadKindFilter>("全部");
  const contextRefreshToken = useAppContextStore(
    (state) => state.contextRefreshToken
  );
  const bumpContextRefreshToken = useAppContextStore(
    (state) => state.bumpContextRefreshToken
  );
  const { searchTerm, normalizedSearchTerm, setSearchTerm } =
    useScopedSearch("workloads");

  useEffect(() => {
    void loadWorkloads();
  }, [clusterId, namespace, statusFilter, contextRefreshToken]);

  const filtered = useMemo(
    () =>
      items.filter((item) => {
        if (kindFilter !== "全部" && item.kind !== kindFilter) {
          return false;
        }

        return [item.kind, item.name, item.namespace, item.image, item.createdAt]
          .join(" ")
          .toLowerCase()
          .includes(normalizedSearchTerm);
      }),
    [items, kindFilter, normalizedSearchTerm]
  );

  const counts = useMemo(() => {
    return kindOptions.reduce<Record<WorkloadKindFilter, number>>(
      (result, kind) => {
        result[kind] =
          kind === "全部"
            ? items.length
            : items.filter((item) => item.kind === kind).length;
        return result;
      },
      {
        全部: 0,
        Deployment: 0,
        StatefulSet: 0,
        DaemonSet: 0,
        Job: 0,
        CronJob: 0
      }
    );
  }, [items]);

  const columns: ColumnsType<WorkloadSummary> = [
    {
      title: "类型",
      dataIndex: "kind",
      width: 132,
      render: (value: WorkloadSummary["kind"]) => renderWorkloadKind(value)
    },
    { title: "名称", dataIndex: "name" },
    { title: "命名空间", dataIndex: "namespace", width: 160 },
    {
      title: "状态",
      width: 120,
      render: (_, record) => (
        <Tag color={statusColor(record.status)}>{record.status}</Tag>
      )
    },
    { title: "副本数", dataIndex: "replicas", width: 110 },
    {
      title: "镜像",
      dataIndex: "image",
      ellipsis: true
    },
    { title: "创建时间", dataIndex: "createdAt", width: 220 },
    {
      title: "操作",
      width: 120,
      render: (_, record) => (
        <Button onClick={() => onOpenWorkload(record)} disabled={busy}>
          详情
        </Button>
      )
    }
  ];

  async function loadWorkloads() {
    if (!clusterId || !namespace) {
      setItems([]);
      setError(undefined);
      setLoading(false);
      return;
    }

    setLoading(true);
    try {
      const nextItems = await workloadService.listWorkloads(
        clusterId,
        namespace,
        statusFilter === "全部"
          ? undefined
          : statusFilter === "健康"
            ? "Healthy"
            : statusFilter === "告警"
              ? "Warning"
              : "Failed"
      );
      setItems(nextItems);
      setError(undefined);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "加载工作负载失败"
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Flex justify="space-between" align="center" gap={16} wrap>
        <div>
          <Typography.Title level={3} style={{ marginBottom: 4 }}>
            工作负载
          </Typography.Title>
          <Typography.Text type="secondary">
            在一个页面中集中查看 Deployment、StatefulSet、DaemonSet、Job 和 CronJob。
          </Typography.Text>
        </div>
        <Space wrap>
          <Segmented<WorkloadStatusFilter>
            options={["全部", "健康", "告警", "失败"]}
            value={statusFilter}
            onChange={(value) => setStatusFilter(value)}
          />
          <ResourceSearchBar
            placeholder="搜索工作负载"
            width={320}
            value={searchTerm}
            onChange={setSearchTerm}
            resultCount={filtered.length}
            scopeLabel="工作负载"
          />
          <Button onClick={() => bumpContextRefreshToken()} loading={loading}>
            刷新
          </Button>
        </Space>
      </Flex>

      <Segmented<WorkloadKindFilter>
        block
        value={kindFilter}
        onChange={(value) => setKindFilter(value)}
        options={kindOptions.map((kind) => ({
          label: `${renderWorkloadKind(kind)} (${counts[kind]})`,
          value: kind
        }))}
      />

      <AsyncFeedback
        loading={loading}
        busy={busy}
        error={error}
        onRetry={() => bumpContextRefreshToken()}
        empty={Boolean(clusterId && namespace) && filtered.length === 0}
        emptyDescription="当前集群、命名空间和筛选条件下没有匹配的工作负载。"
      >
        <Card>
          <Table
            rowKey="uid"
            columns={columns}
            dataSource={filtered}
            pagination={false}
            scroll={{ x: 1100 }}
          />
        </Card>
      </AsyncFeedback>
    </Space>
  );
}

function statusColor(status: WorkloadSummary["status"]) {
  if (status === "Healthy") {
    return "green";
  }
  if (status === "Warning") {
    return "orange";
  }
  return "red";
}

function renderWorkloadKind(kind: WorkloadKindFilter | WorkloadSummary["kind"]) {
  if (kind === "全部") {
    return "全部";
  }
  return kind;
}
