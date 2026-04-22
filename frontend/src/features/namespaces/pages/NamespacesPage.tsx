import { Drawer } from "antd";
import { useState } from "react";

import { useAppContextStore } from "../../../store/app-context";
import { NamespaceListPage } from "./NamespaceListPage";
import { NamespaceOverviewPage } from "./NamespaceOverviewPage";

export function NamespacesPage() {
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const [selectedNamespace, setSelectedNamespace] = useState<string>();

  return (
    <>
      <NamespaceListPage onOpenOverview={(namespace) => setSelectedNamespace(namespace)} />
      <Drawer
        destroyOnClose
        width={820}
        title={selectedNamespace ? `Namespace overview: ${selectedNamespace}` : "Namespace overview"}
        open={Boolean(selectedNamespace)}
        onClose={() => setSelectedNamespace(undefined)}
      >
        <NamespaceOverviewPage clusterId={activeClusterId} namespace={selectedNamespace} />
      </Drawer>
    </>
  );
}
