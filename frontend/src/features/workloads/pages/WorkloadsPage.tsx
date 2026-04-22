import { useEffect, useState } from "react";

import {
  workloadService,
  type WorkloadDetail,
  type WorkloadSummary
} from "../../../services/workload-service";
import { useAppContextStore } from "../../../store/app-context";
import {
  WorkloadActionModals,
  type WorkloadActionMode
} from "../components/WorkloadActionModals";
import { PodDetailPage } from "./PodDetailPage";
import { WorkloadDetailPage } from "./WorkloadDetailPage";
import { WorkloadListPage } from "./WorkloadListPage";

export function WorkloadsPage() {
  const [selectedSummary, setSelectedSummary] = useState<WorkloadSummary>();
  const [selectedWorkload, setSelectedWorkload] = useState<WorkloadDetail>();
  const [selectedPodName, setSelectedPodName] = useState<string>();
  const [actionMode, setActionMode] = useState<WorkloadActionMode | null>(null);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);

  useEffect(() => {
    setSelectedSummary(undefined);
    setSelectedWorkload(undefined);
    setSelectedPodName(undefined);
    setActionMode(null);
  }, [activeClusterId, activeNamespace]);

  return (
    <>
      <WorkloadListPage
        clusterId={activeClusterId}
        namespace={activeNamespace}
        busy={loadingDetail}
        onOpenWorkload={(workload) => void openWorkload(workload)}
      />

      <WorkloadDetailPage
        clusterId={activeClusterId}
        workload={selectedWorkload}
        open={Boolean(selectedWorkload)}
        busy={loadingDetail}
        onClose={() => {
          setSelectedWorkload(undefined);
          setSelectedSummary(undefined);
          setActionMode(null);
        }}
        onOpenPod={(podName) => setSelectedPodName(podName)}
        onOpenAction={(mode) => setActionMode(mode)}
      />

      <PodDetailPage
        clusterId={activeClusterId}
        namespace={selectedWorkload?.namespace}
        podName={selectedPodName}
        open={Boolean(selectedPodName)}
        onClose={() => setSelectedPodName(undefined)}
      />

      <WorkloadActionModals
        clusterId={activeClusterId}
        target={selectedWorkload}
        mode={actionMode}
        onClose={() => setActionMode(null)}
        onCompleted={(options) => {
          if (options?.deleted) {
            setSelectedPodName(undefined);
            setSelectedSummary(undefined);
            setSelectedWorkload(undefined);
            return;
          }

          if (selectedSummary) {
            void openWorkload(selectedSummary);
          }
        }}
      />
    </>
  );

  async function openWorkload(workload: WorkloadSummary) {
    if (!activeClusterId) {
      return;
    }

    setLoadingDetail(true);
    setSelectedSummary(workload);
    try {
      const detail = await workloadService.getWorkload(
        activeClusterId,
        workload.namespace,
        workload.kind,
        workload.name
      );
      setSelectedWorkload(detail);
      setSelectedPodName(undefined);
    } finally {
      setLoadingDetail(false);
    }
  }
}
