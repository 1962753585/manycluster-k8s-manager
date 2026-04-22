import { App as AntApp, Dropdown, Space } from "antd";
import { CopyOutlined, ExportOutlined } from "@ant-design/icons";
import { useState } from "react";

import { yamlService } from "../../../services/yaml-service";

type ExportYamlButtonProps = {
  clusterId?: string;
  namespace?: string;
  kind: string;
  name?: string;
  disabled?: boolean;
  size?: "small" | "middle" | "large";
};

export function ExportYamlButton(props: ExportYamlButtonProps) {
  const { message } = AntApp.useApp();
  const { clusterId, namespace, kind, name, disabled, size } = props;
  const [loading, setLoading] = useState(false);
  const isDisabled = disabled || !clusterId || !namespace || !name;

  return (
    <Space.Compact>
      <Dropdown.Button
        size={size}
        loading={loading}
        disabled={isDisabled}
        menu={{
          items: [
            {
              key: "copy",
              icon: <CopyOutlined />,
              label: "Copy sanitized YAML"
            },
            {
              key: "open-center",
              icon: <ExportOutlined />,
              label: "Open in YAML Center"
            }
          ],
          onClick: ({ key }) => {
            if (key === "copy") {
              void handleExport();
              return;
            }
            openInYamlCenter();
          }
        }}
        onClick={() => void handleExport()}
      >
        Copy YAML
      </Dropdown.Button>
    </Space.Compact>
  );

  async function handleExport() {
    if (!clusterId || !namespace || !name) {
      return;
    }

    setLoading(true);
    try {
      const content = await yamlService.exportYaml(clusterId, namespace, kind, name);
      await navigator.clipboard.writeText(yamlService.sanitizeExport(content));
      void message.success(`Copied YAML for ${kind}/${name}`);
    } catch (err) {
      void message.error(err instanceof Error ? err.message : `Failed to export ${kind}/${name}`);
    } finally {
      setLoading(false);
    }
  }

  function openInYamlCenter() {
    if (!clusterId || !namespace || !name) {
      return;
    }

    const params = new URLSearchParams({
      cluster: clusterId,
      namespace,
      kind,
      name,
      action: "export"
    });
    window.location.assign(`/yaml?${params.toString()}`);
  }
}
