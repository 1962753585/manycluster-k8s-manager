import { Card, Descriptions, Empty, Progress, Space, Statistic, Table, Tag, Typography } from "antd";
import axios from "axios";
import { useEffect, useMemo, useState } from "react";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";

type NamespaceOverview = {
  namespace: {
    name: string;
    status: string;
    labels: Record<string, string>;
    annotations: Record<string, string>;
    createdAt: string;
  };
  resourceCounts: Record<string, number>;
  resourceQuotas: Array<{
    name: string;
    hard: Record<string, string>;
    used: Record<string, string>;
  }>;
  storageClasses: string[];
};

type NamespaceOverviewResponse = {
  namespace: {
    name: string;
    status: string;
    labels?: Record<string, string> | null;
    annotations?: Record<string, string> | null;
    createdAt: string;
  };
  resourceCounts?: Record<string, number> | null;
  resourceQuotas?: Array<{
    name: string;
    hard?: Record<string, string> | null;
    used?: Record<string, string> | null;
  }> | null;
  storageClasses?: string[] | null;
};

type NamespaceOverviewPageProps = {
  clusterId?: string;
  namespace?: string;
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 8000
});

function normalizeOverview(data: NamespaceOverviewResponse): NamespaceOverview {
  return {
    namespace: {
      ...data.namespace,
      labels: data.namespace.labels ?? {},
      annotations: data.namespace.annotations ?? {}
    },
    resourceCounts: data.resourceCounts ?? {},
    resourceQuotas: (data.resourceQuotas ?? []).map((quota) => ({
      ...quota,
      hard: quota.hard ?? {},
      used: quota.used ?? {}
    })),
    storageClasses: data.storageClasses ?? []
  };
}

export function NamespaceOverviewPage({ clusterId, namespace }: NamespaceOverviewPageProps) {
  const [overview, setOverview] = useState<NamespaceOverview>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();

  useEffect(() => {
    if (!clusterId || !namespace) {
      setOverview(undefined);
      return;
    }

    setLoading(true);
    void client
      .get<{ data: NamespaceOverviewResponse }>(`/clusters/${clusterId}/namespaces/${namespace}/overview`)
      .then(({ data }) => {
        setOverview(normalizeOverview(data.data));
        setError(undefined);
      })
      .catch((err: Error) => {
        setError(err.message);
        setOverview(undefined);
      })
      .finally(() => setLoading(false));
  }, [clusterId, namespace]);

  const resourceRows = useMemo(
    () =>
      Object.entries(overview?.resourceCounts ?? {}).map(([kind, count]) => ({
        key: kind,
        kind,
        count
      })),
    [overview?.resourceCounts]
  );

  if (!clusterId || !namespace) {
    return <Empty description="Select a namespace to inspect resources and quota usage." />;
  }

  return (
    <AsyncFeedback loading={loading} error={error}>
      {overview ? (
        <Space direction="vertical" size="large" style={{ width: "100%" }}>
          <Descriptions bordered size="small" column={1}>
            <Descriptions.Item label="Status">
              <Tag color={overview.namespace.status === "Active" ? "green" : "orange"}>
                {overview.namespace.status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Created At">{overview.namespace.createdAt}</Descriptions.Item>
            <Descriptions.Item label="Labels">
              <Space wrap>
                {Object.entries(overview.namespace.labels).length
                  ? Object.entries(overview.namespace.labels).map(([key, value]) => (
                      <Tag key={key}>{`${key}=${value}`}</Tag>
                    ))
                  : "-"}
              </Space>
            </Descriptions.Item>
            <Descriptions.Item label="Annotations">
              <Space wrap>
                {Object.entries(overview.namespace.annotations).length
                  ? Object.entries(overview.namespace.annotations).map(([key, value]) => (
                      <Tag key={key}>{`${key}=${value}`}</Tag>
                    ))
                  : "-"}
              </Space>
            </Descriptions.Item>
          </Descriptions>

          <Card>
            <Space size="large" wrap>
              {resourceRows.map((row) => (
                <Statistic key={row.key} title={row.kind} value={row.count} />
              ))}
            </Space>
          </Card>

          <Card title="Resource Quotas">
            {overview.resourceQuotas.length ? (
              <Space direction="vertical" size="middle" style={{ width: "100%" }}>
                {overview.resourceQuotas.map((quota) => (
                  <Card key={quota.name} size="small" title={quota.name}>
                    <Space direction="vertical" style={{ width: "100%" }}>
                      {Object.entries(quota.hard).map(([resource, hardValue]) => {
                        const usedValue = quota.used[resource] ?? "0";
                        const percent = quotaPercent(usedValue, hardValue);
                        return (
                          <div key={resource}>
                            <Typography.Text>
                              {resource}: {usedValue} / {hardValue}
                            </Typography.Text>
                            <Progress percent={percent} size="small" />
                          </div>
                        );
                      })}
                    </Space>
                  </Card>
                ))}
              </Space>
            ) : (
              <Typography.Text type="secondary">No resource quota objects found.</Typography.Text>
            )}
          </Card>

          <Card title="Quick Resource Summary">
            <Table
              rowKey="key"
              size="small"
              pagination={false}
              dataSource={resourceRows}
              columns={[
                { title: "Kind", dataIndex: "kind" },
                { title: "Count", dataIndex: "count" }
              ]}
            />
          </Card>
        </Space>
      ) : null}
    </AsyncFeedback>
  );
}

function quotaPercent(used: string, hard: string) {
  const usedValue = Number.parseFloat(used);
  const hardValue = Number.parseFloat(hard);
  if (!Number.isFinite(usedValue) || !Number.isFinite(hardValue) || hardValue <= 0) {
    return 0;
  }
  return Math.max(0, Math.min(100, Math.round((usedValue / hardValue) * 100)));
}
