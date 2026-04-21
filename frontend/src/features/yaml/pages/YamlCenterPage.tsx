import { useMemo, useState } from "react";
import { Button, Card, Col, Row, Select, Space, Typography } from "antd";

import { YamlEditorCard } from "../../../components/yaml/YamlEditorCard";
import { YamlImportButton } from "../../../components/yaml/YamlImportButton";
import { YamlPreviewCard } from "../../../components/yaml/YamlPreviewCard";
import { clusterService } from "../../../services/cluster-service";
import { yamlService } from "../../../services/yaml-service";
import { useAppContextStore } from "../../../store/app-context";

const templates = {
  Deployment: `apiVersion: apps/v1
kind: Deployment
metadata:
  name: demo-app
spec:
  replicas: 1
  selector:
    matchLabels:
      app: demo-app
  template:
    metadata:
      labels:
        app: demo-app
    spec:
      containers:
        - name: demo-app
          image: nginx:1.27
          ports:
            - containerPort: 80`,
  Service: `apiVersion: v1
kind: Service
metadata:
  name: demo-app
spec:
  selector:
    app: demo-app
  ports:
    - port: 80
      targetPort: 80`
};

export function YamlCenterPage() {
  const activeClusterId = useAppContextStore((state) => state.activeClusterId) ?? "cluster-dev";
  const activeNamespace = useAppContextStore((state) => state.activeNamespace) ?? "default";
  const [yaml, setYaml] = useState(templates.Deployment);
  const [exportedYaml, setExportedYaml] = useState("");
  const [template, setTemplate] = useState<keyof typeof templates>("Deployment");
  const [lastResult, setLastResult] = useState<string>("No apply yet.");

  const exportTarget = useMemo(() => ({ kind: template, name: "demo-app" }), [template]);

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <div>
        <Typography.Title level={3} style={{ marginBottom: 4 }}>
          YAML Center
        </Typography.Title>
        <Typography.Text type="secondary">
          Direct YAML apply and export workflow for kubectl-level operations.
        </Typography.Text>
      </div>

      <Card>
        <Space wrap>
          <Select
            value={template}
            options={Object.keys(templates).map((item) => ({ label: item, value: item }))}
            onChange={(value) => {
              const next = value as keyof typeof templates;
              setTemplate(next);
              setYaml(templates[next]);
            }}
          />
          <YamlImportButton onLoaded={setYaml} />
          <Button onClick={() => setYaml(yamlService.formatYaml(yaml))}>Format Locally</Button>
          <Button
            type="primary"
            onClick={async () => {
              const result = await yamlService.applyYaml({
                clusterId: activeClusterId,
                namespace: activeNamespace,
                yaml
              });
              setLastResult(result.summary);
            }}
          >
            Apply YAML
          </Button>
          <Button
            onClick={async () => {
              const raw = await yamlService.exportYaml(activeClusterId, activeNamespace, exportTarget.kind, exportTarget.name);
              setExportedYaml(yamlService.sanitizeExport(raw));
            }}
          >
            Export Sanitized YAML
          </Button>
          <Button onClick={() => void clusterService.listClusters()}>Refresh Cluster Context</Button>
        </Space>
      </Card>

      <Row gutter={[16, 16]}>
        <Col span={12}>
          <YamlEditorCard title="Editor" value={yaml} onChange={setYaml} onFormat={() => setYaml(yamlService.formatYaml(yaml))} />
        </Col>
        <Col span={12}>
          <YamlPreviewCard
            title="Export Preview"
            content={exportedYaml || "# Export a resource to view sanitized YAML here."}
          />
        </Col>
      </Row>

      <Card title="Last Apply Result">{lastResult}</Card>
    </Space>
  );
}
