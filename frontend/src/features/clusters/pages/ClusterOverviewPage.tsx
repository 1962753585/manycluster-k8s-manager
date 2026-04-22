import { Card, Descriptions, Empty, Space, Statistic, Table, Tag, Typography } from "antd";

import type { ClusterOverview } from "../../../services/cluster-service";

type ClusterOverviewPageProps = {
  overview?: ClusterOverview;
};

export function ClusterOverviewPage({ overview }: ClusterOverviewPageProps) {
  if (!overview) {
    return <Empty description="选择一个集群后，可查看节点、命名空间和核心资源概览。" />;
  }

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Descriptions bordered column={2} size="small">
        <Descriptions.Item label="别名">{overview.alias}</Descriptions.Item>
        <Descriptions.Item label="状态">
          <Tag color={overview.status === "online" ? "green" : overview.status === "offline" ? "red" : "default"}>
            {overview.status}
          </Tag>
        </Descriptions.Item>
        <Descriptions.Item label="API Server">{overview.server}</Descriptions.Item>
        <Descriptions.Item label="版本">{overview.version}</Descriptions.Item>
        <Descriptions.Item label="节点数">{overview.nodeCount}</Descriptions.Item>
        <Descriptions.Item label="命名空间数">{overview.namespaceCount}</Descriptions.Item>
        <Descriptions.Item label="最近检测">{overview.lastCheckedAt || "-"}</Descriptions.Item>
        <Descriptions.Item label="备注">{overview.notes || "-"}</Descriptions.Item>
      </Descriptions>

      <Card>
        <Space size="large" wrap>
          {overview.resourceCounts.map((item) => (
            <Statistic key={item.kind} title={item.kind} value={item.count} />
          ))}
        </Space>
      </Card>

      <Card title="命名空间">
        <Space wrap>
          {overview.namespaces.length ? overview.namespaces.map((item) => <Tag key={item}>{item}</Tag>) : <Typography.Text type="secondary">当前没有返回命名空间摘要。</Typography.Text>}
        </Space>
      </Card>

      <Card title="节点">
        <Table
          rowKey="name"
          pagination={false}
          dataSource={overview.nodes}
          columns={[
            { title: "名称", dataIndex: "name" },
            { title: "版本", dataIndex: "version", render: (value: string | undefined) => value || "-" },
            { title: "内网 IP", dataIndex: "internalIP", render: (value: string | undefined) => value || "-" },
            {
              title: "就绪",
              render: (_, record: ClusterOverview["nodes"][number]) => (
                <Tag color={record.ready ? "green" : "red"}>{record.ready ? "就绪" : "未就绪"}</Tag>
              )
            }
          ]}
        />
      </Card>
    </Space>
  );
}
