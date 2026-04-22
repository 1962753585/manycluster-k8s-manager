import { Drawer } from "antd";
import { useState } from "react";

import type { ClusterOverview } from "../../../services/cluster-service";
import { ClusterListPage } from "./ClusterListPage";
import { ClusterOverviewPage } from "./ClusterOverviewPage";

export function ClustersPage() {
  const [selected, setSelected] = useState<ClusterOverview>();

  return (
    <>
      <ClusterListPage
        onOpenOverview={(_, overview) => {
          setSelected(overview);
        }}
      />
      <Drawer
        destroyOnClose
        width={860}
        title={selected?.alias ?? "集群概览"}
        open={Boolean(selected)}
        onClose={() => setSelected(undefined)}
      >
        <ClusterOverviewPage overview={selected} />
      </Drawer>
    </>
  );
}
