import { App as AntApp, Segmented, Space } from "antd";
import { useState } from "react";

import { useAppContextStore } from "../../../store/app-context";
import { ConfigResourcePages } from "./ConfigResourcePages";
import { PvcPages } from "./PvcPages";
import { ServicePages } from "./ServicePages";

type ResourceSection = "服务" | "配置" | "PVC";

export function ResourcesPage() {
  const { message } = AntApp.useApp();
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const [section, setSection] = useState<ResourceSection>("服务");

  const sharedProps = {
    clusterId: activeClusterId,
    namespace: activeNamespace,
    searchTerm,
    onSearchTermChange: setSearchTerm,
    onFeedback: (status: "success" | "error", title: string, description?: string) => {
      void message.open({
        type: status,
        content: description ? `${title}: ${description}` : title
      });
    }
  };

  return (
    <Space direction="vertical" size="large" style={{ width: "100%" }}>
      <Segmented<ResourceSection>
        block
        value={section}
        onChange={(value) => setSection(value)}
        options={[
          { label: "服务", value: "服务" },
          { label: "ConfigMap / Secret", value: "配置" },
          { label: "PVC", value: "PVC" }
        ]}
      />

      {section === "服务" ? <ServicePages {...sharedProps} /> : null}
      {section === "配置" ? <ConfigResourcePages {...sharedProps} /> : null}
      {section === "PVC" ? <PvcPages {...sharedProps} /> : null}
    </Space>
  );
}
