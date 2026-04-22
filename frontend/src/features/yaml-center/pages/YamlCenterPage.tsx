import {
  Alert,
  App as AntApp,
  Button,
  Card,
  Col,
  Descriptions,
  Input,
  Row,
  Select,
  Space,
  Table,
  Tag,
  Typography
} from "antd";
import { useEffect, useMemo, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";

import { AsyncFeedback } from "../../../components/feedback/AsyncFeedback";
import { YamlEditorCard } from "../../../components/yaml/YamlEditorCard";
import { YamlImportButton } from "../../../components/yaml/YamlImportButton";
import { YamlPreviewCard } from "../../../components/yaml/YamlPreviewCard";
import { useAsyncAction } from "../../../hooks/useAsyncAction";
import { clusterService } from "../../../services/cluster-service";
import { namespaceService } from "../../../services/namespace-service";
import { yamlService, type YamlApplyResult } from "../../../services/yaml-service";
import { useAppContextStore } from "../../../store/app-context";
import { validateYamlManifest } from "../utils/yamlValidation";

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
      targetPort: 80`,
  ConfigMap: `apiVersion: v1
kind: ConfigMap
metadata:
  name: demo-config
data:
  APP_ENV: dev
  LOG_LEVEL: info`
};

type ExportTargetKind = "Deployment" | "Service" | "ConfigMap" | "Secret" | "PersistentVolumeClaim";

type ApplyResultState = {
  result: YamlApplyResult;
  executedAt: string;
  clusterId: string;
  namespace: string;
};

export function YamlCenterPage() {
  const { message } = AntApp.useApp();
  const [searchParams, setSearchParams] = useSearchParams();
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const clusterOptions = useAppContextStore((state) => state.clusterOptions);
  const namespaceOptions = useAppContextStore((state) => state.namespaceOptions);
  const setCluster = useAppContextStore((state) => state.setCluster);
  const setNamespace = useAppContextStore((state) => state.setNamespace);
  const replaceContextOptions = useAppContextStore((state) => state.replaceContextOptions);
  const { busy, run } = useAsyncAction();
  const initialQueryApplied = useRef(false);
  const lastAutoExportRef = useRef<string>();

  const [yaml, setYaml] = useState(templates.Deployment);
  const [template, setTemplate] = useState<keyof typeof templates>("Deployment");
  const [exportKind, setExportKind] = useState<ExportTargetKind>("Deployment");
  const [resourceName, setResourceName] = useState("demo-app");
  const [exportedYaml, setExportedYaml] = useState("");
  const [applyResult, setApplyResult] = useState<ApplyResultState>();
  const [error, setError] = useState<string>();

  const validation = useMemo(() => validateYamlManifest(yaml), [yaml]);
  const effectiveClusterId = activeClusterId ?? clusterOptions[0]?.value;
  const effectiveNamespace = activeNamespace ?? namespaceOptions[0]?.value ?? "default";

  useEffect(() => {
    const nextCluster = searchParams.get("cluster");
    const nextNamespace = searchParams.get("namespace");
    const nextKind = searchParams.get("kind");
    const nextName = searchParams.get("name");

    if (!initialQueryApplied.current) {
      initialQueryApplied.current = true;

      if (nextCluster) {
        const option = clusterOptions.find((item) => item.value === nextCluster);
        setCluster(nextCluster, option?.label ?? nextCluster);
      }

      if (nextNamespace) {
        setNamespace(nextNamespace);
      }

      if (isExportTargetKind(nextKind)) {
        setExportKind(nextKind);
      }

      if (nextName) {
        setResourceName(nextName);
      }

      return;
    }

    if (isExportTargetKind(nextKind)) {
      setExportKind(nextKind);
    }

    if (nextName) {
      setResourceName(nextName);
    }
  }, [clusterOptions, searchParams, setCluster, setNamespace]);

  useEffect(() => {
    if (searchParams.get("action") !== "export") {
      return;
    }
    if (!effectiveClusterId || !resourceName) {
      return;
    }

    const paramsKey = [
      searchParams.get("cluster"),
      searchParams.get("namespace"),
      searchParams.get("kind"),
      searchParams.get("name")
    ].join(":");

    if (lastAutoExportRef.current === paramsKey) {
      return;
    }

    lastAutoExportRef.current = paramsKey;
    void handleExport(true);
  }, [effectiveClusterId, effectiveNamespace, exportKind, resourceName, searchParams]);

  return (
    <AsyncFeedback busy={busy} error={error} onRetry={() => setError(undefined)}>
      <Space direction="vertical" size="large" style={{ width: "100%" }}>
        <div>
          <Typography.Title level={3} style={{ marginBottom: 4 }}>
            YAML Center
          </Typography.Title>
          <Typography.Text type="secondary">
            Target a cluster and namespace, validate manifest structure locally, then apply or export
            sanitized YAML for reuse.
          </Typography.Text>
        </div>

        <Card title="Target Context">
          <Space wrap size="middle">
            <Select
              style={{ width: 220 }}
              placeholder="Select cluster"
              value={activeClusterId}
              options={clusterOptions}
              onChange={(value, option) =>
                setCluster(
                  value || undefined,
                  Array.isArray(option) ? undefined : String(option?.label ?? value ?? "")
                )
              }
            />
            <Select
              style={{ width: 220 }}
              placeholder="Select namespace"
              value={activeNamespace}
              options={namespaceOptions}
              onChange={(value) => setNamespace(value || undefined)}
            />
            <Select
              style={{ width: 180 }}
              value={exportKind}
              options={[
                { label: "Deployment", value: "Deployment" },
                { label: "Service", value: "Service" },
                { label: "ConfigMap", value: "ConfigMap" },
                { label: "Secret", value: "Secret" },
                { label: "PersistentVolumeClaim", value: "PersistentVolumeClaim" }
              ]}
              onChange={(value) => setExportKind(value as ExportTargetKind)}
            />
            <Input
              style={{ width: 240 }}
              placeholder="Resource name"
              value={resourceName}
              onChange={(event) => setResourceName(event.target.value)}
            />
            <Button
              loading={busy}
              onClick={() => void handleRefreshContext()}
            >
              Refresh Context
            </Button>
          </Space>
        </Card>

        <Card title="Manifest Actions">
          <Space wrap>
            <Select
              value={template}
              options={Object.keys(templates).map((item) => ({
                label: `${item} template`,
                value: item
              }))}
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
              loading={busy}
              disabled={!effectiveClusterId || !effectiveNamespace || !validation.isValid}
              onClick={() => void handleApply()}
            >
              Apply YAML
            </Button>
            <Button
              loading={busy}
              disabled={!effectiveClusterId || !effectiveNamespace || !resourceName.trim()}
              onClick={() => void handleExport()}
            >
              Export Sanitized YAML
            </Button>
            <Button
              disabled={!exportedYaml}
              onClick={() => {
                setYaml(exportedYaml);
                setTemplate("Deployment");
              }}
            >
              Load Export Into Editor
            </Button>
          </Space>
        </Card>

        <Row gutter={[16, 16]}>
          <Col xs={24} xl={14}>
            <YamlEditorCard
              title="Manifest Editor"
              value={yaml}
              onChange={setYaml}
              onFormat={() => setYaml(yamlService.formatYaml(yaml))}
            />
          </Col>
          <Col xs={24} xl={10}>
            <Space direction="vertical" size="large" style={{ width: "100%" }}>
              <Card title="Validation Feedback">
                <Space direction="vertical" size="middle" style={{ width: "100%" }}>
                  <Alert
                    type={
                      validation.issues.some((issue) => issue.level === "error")
                        ? "error"
                        : validation.issues.length > 0
                          ? "warning"
                          : "success"
                    }
                    showIcon
                    message={
                      validation.issues.some((issue) => issue.level === "error")
                        ? "Manifest validation found blocking issues."
                        : validation.issues.length > 0
                          ? "Manifest is parsable enough to continue, with warnings."
                          : "Manifest looks ready to apply."
                    }
                    description={
                      validation.issues.length > 0 ? (
                        <Space direction="vertical" size={4}>
                          {validation.issues.map((issue) => (
                            <Typography.Text key={`${issue.level}-${issue.message}`} type="secondary">
                              {`${issue.level.toUpperCase()}: ${issue.message}`}
                            </Typography.Text>
                          ))}
                        </Space>
                      ) : (
                        `Detected ${validation.documents.length} document(s).`
                      )
                    }
                  />

                  <Table
                    size="small"
                    pagination={false}
                    rowKey="index"
                    dataSource={validation.documents}
                    columns={[
                      { title: "Doc", dataIndex: "index", width: 72 },
                      {
                        title: "Kind",
                        render: (_, record) =>
                          record.empty ? <Tag>Empty</Tag> : record.kind ?? <Tag color="red">Missing</Tag>
                      },
                      {
                        title: "Name",
                        render: (_, record) => record.name ?? <Tag color="red">Missing</Tag>
                      }
                    ]}
                  />
                </Space>
              </Card>

              <YamlPreviewCard
                title="Export Preview"
                content={exportedYaml || "# Export a resource to view sanitized YAML here."}
                extra={
                  <Button
                    disabled={!exportedYaml}
                    onClick={() => {
                      void navigator.clipboard.writeText(exportedYaml);
                      void message.success("Copied sanitized YAML");
                    }}
                  >
                    Copy Preview
                  </Button>
                }
              />
            </Space>
          </Col>
        </Row>

        <Card title="Last Apply Result">
          {applyResult ? (
            <Space direction="vertical" size="middle" style={{ width: "100%" }}>
              <Descriptions bordered size="small" column={2}>
                <Descriptions.Item label="Cluster">{applyResult.clusterId}</Descriptions.Item>
                <Descriptions.Item label="Namespace">{applyResult.namespace}</Descriptions.Item>
                <Descriptions.Item label="Executed At">{applyResult.executedAt}</Descriptions.Item>
                <Descriptions.Item label="Summary" span={2}>
                  {applyResult.result.summary}
                </Descriptions.Item>
              </Descriptions>
              {applyResult.result.warnings?.length ? (
                <Alert
                  type="warning"
                  showIcon
                  message="Apply warnings"
                  description={applyResult.result.warnings.join("; ")}
                />
              ) : null}
            </Space>
          ) : (
            <Typography.Text type="secondary">
              No apply result yet. Apply a validated manifest to see execution feedback here.
            </Typography.Text>
          )}
        </Card>
      </Space>
    </AsyncFeedback>
  );

  function updateSearchParams(nextKind: ExportTargetKind, nextName: string) {
    const nextParams = new URLSearchParams(searchParams);
    nextParams.set("kind", nextKind);
    nextParams.set("name", nextName);
    if (effectiveClusterId) {
      nextParams.set("cluster", effectiveClusterId);
    }
    if (effectiveNamespace) {
      nextParams.set("namespace", effectiveNamespace);
    }
    setSearchParams(nextParams, { replace: true });
  }

  async function handleApply() {
    if (!effectiveClusterId || !effectiveNamespace) {
      setError("Select a cluster and namespace before applying YAML.");
      return;
    }
    if (!validation.isValid) {
      setError("Fix validation errors before applying YAML.");
      return;
    }

    try {
      const result = await run(
        () =>
          yamlService.applyYaml({
            clusterId: effectiveClusterId,
            namespace: effectiveNamespace,
            yaml
          }) as Promise<YamlApplyResult>,
        {
          successTitle: "Applied YAML",
          successDescription: `Applied manifest to ${effectiveClusterId}/${effectiveNamespace}`,
          resultTitle: "YAML apply result",
          resultDescription: (nextResult) => nextResult.summary,
          resultDetails: (nextResult) => nextResult.warnings?.join("\n"),
          refreshOnSuccess: true
        }
      );

      setApplyResult({
        result,
        executedAt: new Date().toLocaleString(),
        clusterId: effectiveClusterId,
        namespace: effectiveNamespace
      });
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to apply YAML");
    }
  }

  async function handleExport(autoTriggered = false) {
    if (!effectiveClusterId || !effectiveNamespace || !resourceName.trim()) {
      setError("Select a cluster, namespace, and resource name before exporting YAML.");
      return;
    }

    updateSearchParams(exportKind, resourceName.trim());

    try {
      const raw = await run(
        () =>
          yamlService.exportYaml(
            effectiveClusterId,
            effectiveNamespace,
            exportKind,
            resourceName.trim()
          ),
        {
          successTitle: autoTriggered
            ? () => "Loaded resource YAML into preview"
            : `Exported ${exportKind}/${resourceName.trim()}`,
          resultTitle: `YAML export: ${exportKind}/${resourceName.trim()}`,
          resultDescription: () => "Sanitized YAML was generated for the current resource.",
          resultDetails: (content) => yamlService.sanitizeExport(content)
        }
      );

      setExportedYaml(yamlService.sanitizeExport(raw));
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to export YAML");
    }
  }

  async function handleRefreshContext() {
    try {
      await run(
        async () => {
          const clusters = await clusterService.listClusters();
          const nextClusterOptions = clusters.map((cluster) => ({
            label: cluster.alias,
            value: cluster.id,
            disabled: cluster.status === "disabled"
          }));

          const targetClusterId = effectiveClusterId ?? nextClusterOptions[0]?.value;
          const namespaces = await namespaceService.listNamespaces(targetClusterId);

          replaceContextOptions(
            nextClusterOptions,
            namespaces.map((namespace) => ({
              label: namespace.name,
              value: namespace.name
            }))
          );

          if (!activeClusterId && targetClusterId) {
            const targetCluster = nextClusterOptions.find((item) => item.value === targetClusterId);
            setCluster(targetClusterId, targetCluster?.label ?? targetClusterId);
          }

          if (!activeNamespace && namespaces[0]) {
            setNamespace(namespaces[0].name);
          }
        },
        {
          successTitle: "Refreshed cluster context",
          successDescription: "Cluster and namespace options were reloaded."
        }
      );
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to refresh context");
    }
  }
}

function isExportTargetKind(value: string | null): value is ExportTargetKind {
  return (
    value === "Deployment" ||
    value === "Service" ||
    value === "ConfigMap" ||
    value === "Secret" ||
    value === "PersistentVolumeClaim"
  );
}
