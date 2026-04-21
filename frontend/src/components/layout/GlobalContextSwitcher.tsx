import { Select, Space } from "antd";

import { useAppContextStore } from "../../store/app-context";

export function GlobalContextSwitcher() {
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const clusterOptions = useAppContextStore((state) => state.clusterOptions);
  const namespaceOptions = useAppContextStore((state) => state.namespaceOptions);
  const setCluster = useAppContextStore((state) => state.setCluster);
  const setNamespace = useAppContextStore((state) => state.setNamespace);

  return (
    <Space>
      <Select
        style={{ width: 180 }}
        placeholder="Select cluster"
        options={clusterOptions}
        value={activeClusterId}
        onChange={(value, option) =>
          setCluster(
            value || undefined,
            Array.isArray(option) ? undefined : String(option?.label ?? "")
          )
        }
      />
      <Select
        style={{ width: 180 }}
        placeholder="Select namespace"
        options={namespaceOptions}
        value={activeNamespace}
        onChange={(value) => setNamespace(value || undefined)}
      />
    </Space>
  );
}
