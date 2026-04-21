import { create } from "zustand";

export type OperationStatus = "success" | "error" | "info" | "warning";

export type FeedbackMessage = {
  id: string;
  title: string;
  description?: string;
  status: OperationStatus;
};

export type OperationResult = {
  title: string;
  description: string;
  details?: string;
};

export type ClusterContextOption = {
  label: string;
  value: string;
  disabled?: boolean;
};

export type NamespaceContextOption = {
  label: string;
  value: string;
  disabled?: boolean;
};

type AppContextState = {
  activeClusterId?: string;
  activeClusterName?: string;
  activeNamespace?: string;
  searchTerm: string;
  feedbackQueue: FeedbackMessage[];
  pendingRequests: number;
  activeResult?: OperationResult;
  contextRefreshToken: number;
  clusterOptions: ClusterContextOption[];
  namespaceOptions: NamespaceContextOption[];
  setCluster: (clusterId?: string, clusterName?: string) => void;
  setNamespace: (namespace?: string) => void;
  setSearchTerm: (value: string) => void;
  replaceContextOptions: (
    clusters: ClusterContextOption[],
    namespaces: NamespaceContextOption[]
  ) => void;
  pushFeedback: (feedback: FeedbackMessage) => void;
  shiftFeedback: () => void;
  openResult: (result: OperationResult) => void;
  clearActiveResult: () => void;
  startRequest: () => void;
  finishRequest: () => void;
  bumpContextRefreshToken: () => void;
};

export const useAppContextStore = create<AppContextState>((set) => ({
  activeClusterId: undefined,
  activeClusterName: undefined,
  activeNamespace: undefined,
  searchTerm: "",
  feedbackQueue: [],
  pendingRequests: 0,
  activeResult: undefined,
  contextRefreshToken: 0,
  clusterOptions: [],
  namespaceOptions: [],
  setCluster: (activeClusterId, activeClusterName) =>
    set((state) => ({
      activeClusterId,
      activeClusterName,
      activeNamespace: state.activeClusterId === activeClusterId ? state.activeNamespace : undefined,
      contextRefreshToken: state.contextRefreshToken + 1
    })),
  setNamespace: (activeNamespace) =>
    set((state) => ({
      activeNamespace,
      contextRefreshToken: state.contextRefreshToken + 1
    })),
  setSearchTerm: (searchTerm) => set({ searchTerm }),
  replaceContextOptions: (clusterOptions, namespaceOptions) =>
    set({ clusterOptions, namespaceOptions }),
  pushFeedback: (feedback) =>
    set((state) => ({ feedbackQueue: [...state.feedbackQueue, feedback] })),
  shiftFeedback: () =>
    set((state) => ({ feedbackQueue: state.feedbackQueue.slice(1) })),
  openResult: (activeResult) => set({ activeResult }),
  clearActiveResult: () => set({ activeResult: undefined }),
  startRequest: () =>
    set((state) => ({ pendingRequests: state.pendingRequests + 1 })),
  finishRequest: () =>
    set((state) => ({
      pendingRequests: Math.max(0, state.pendingRequests - 1)
    })),
  bumpContextRefreshToken: () =>
    set((state) => ({ contextRefreshToken: state.contextRefreshToken + 1 }))
}));
