import axios from "axios";

export type ClusterStatus = "online" | "offline" | "disabled";

export type ClusterSummary = {
  id: string;
  alias: string;
  server: string;
  status: ClusterStatus;
  version: string;
  nodeCount: number;
  namespaceCount: number;
  labels: string[];
  lastCheckedAt: string;
};

export type ClusterOverview = ClusterSummary & {
  notes?: string;
  namespaces: string[];
  nodes: Array<{
    name: string;
    version?: string;
    internalIP?: string;
    ready: boolean;
  }>;
  resourceCounts: Array<{
    kind: string;
    count: number;
  }>;
};

export type ClusterUpsertPayload = {
  alias: string;
  server?: string;
  token?: string;
  kubeconfig?: string;
  contextName?: string;
  labels?: string[];
  notes?: string;
};

type ClusterRecord = {
  id: string;
  apiServer?: string;
  displayName?: string;
  status?: string;
  k8sVersion?: string;
  nodeCount?: number;
  namespaceCount?: number;
  labels?: Array<{ key: string; value: string }>;
  lastCheckedAt?: string;
  enabled?: boolean;
  remark?: string;
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 8000
});

const mockClusters: ClusterOverview[] = [
  {
    id: "cluster-dev",
    alias: "Dev Cluster",
    server: "https://10.0.0.11:6443",
    status: "online",
    version: "v1.31.2",
    nodeCount: 3,
    namespaceCount: 8,
    labels: ["env:dev", "region:hz"],
    lastCheckedAt: "2026-04-21T11:10:00+08:00",
    notes: "Shared development cluster",
    namespaces: ["default", "kube-system", "platform"],
    nodes: [
      { name: "dev-control-1", version: "v1.31.2", internalIP: "10.0.0.11", ready: true },
      { name: "dev-worker-1", version: "v1.31.2", internalIP: "10.0.0.12", ready: true },
      { name: "dev-worker-2", version: "v1.31.2", internalIP: "10.0.0.13", ready: true }
    ],
    resourceCounts: [
      { kind: "Pods", count: 36 },
      { kind: "Deployments", count: 14 },
      { kind: "Services", count: 21 }
    ]
  },
  {
    id: "cluster-prod",
    alias: "Prod Cluster",
    server: "https://10.0.1.10:6443",
    status: "offline",
    version: "v1.30.8",
    nodeCount: 5,
    namespaceCount: 12,
    labels: ["env:prod", "region:sh"],
    lastCheckedAt: "2026-04-21T10:54:00+08:00",
    notes: "Offline state keeps last known summary.",
    namespaces: ["default", "payments", "infra"],
    nodes: [
      { name: "prod-control-1", version: "v1.30.8", internalIP: "10.0.1.10", ready: false },
      { name: "prod-worker-1", version: "v1.30.8", internalIP: "10.0.1.11", ready: false }
    ],
    resourceCounts: [
      { kind: "Pods", count: 82 },
      { kind: "Deployments", count: 27 },
      { kind: "Services", count: 34 }
    ]
  }
];

function toSummary(cluster: ClusterOverview): ClusterSummary {
  const { namespaces, nodes, resourceCounts, notes, ...summary } = cluster;
  return summary;
}

function mapLabels(labels?: Array<{ key: string; value: string }>): string[] {
  return (labels ?? []).map((label) => `${label.key}=${label.value}`);
}

function mapStatus(status?: string, enabled?: boolean): ClusterStatus {
  if (enabled === false) {
    return "disabled";
  }
  if (status === "offline") {
    return "offline";
  }
  return "online";
}

function mapCluster(record: ClusterRecord): ClusterSummary {
  return {
    id: record.id,
    alias: record.displayName || record.id,
    server: record.apiServer || "",
    status: mapStatus(record.status, record.enabled),
    version: record.k8sVersion || "-",
    nodeCount: record.nodeCount ?? 0,
    namespaceCount: record.namespaceCount ?? 0,
    labels: mapLabels(record.labels),
    lastCheckedAt: record.lastCheckedAt || ""
  };
}

async function fallback<T>(request: () => Promise<T>, mock: T): Promise<T> {
  try {
    return await request();
  } catch {
    return mock;
  }
}

export const clusterService = {
  listClusters() {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: ClusterRecord[] }>("/clusters");
        return data.data.map(mapCluster);
      },
      mockClusters.map(toSummary)
    );
  },

  getClusterOverview(id: string) {
    return fallback<ClusterOverview>(
      async (): Promise<ClusterOverview> => {
        const { data } = await client.get<{
          data: {
            cluster: ClusterRecord;
            nodes?: Array<{ name: string; status?: string }>;
            namespaces?: Array<{ name: string }>;
            resourceSummary?: Record<string, number>;
          };
        }>(`/clusters/${id}/overview`);

        const payload = data.data;
        const summary = mapCluster(payload.cluster);

        return {
          ...summary,
          notes: payload.cluster.remark,
          namespaces: (payload.namespaces ?? []).map((item) => item.name),
          nodes: (payload.nodes ?? []).map((item) => ({
            name: item.name,
            ready: item.status === "True"
          })),
          resourceCounts: Object.entries(payload.resourceSummary ?? {}).map(([kind, count]) => ({
            kind,
            count
          }))
        };
      },
      mockClusters.find((cluster) => cluster.id === id) ?? mockClusters[0]
    );
  },

  createCluster(payload: ClusterUpsertPayload) {
    return fallback(
      async () => {
        const body =
          payload.kubeconfig != null
            ? {
                mode: "kubeconfig",
                displayName: payload.alias,
                kubeconfigContent: payload.kubeconfig,
                contexts: payload.contextName ? [payload.contextName] : [],
                labels: payload.labels?.map(parseLabel) ?? [],
                remark: payload.notes ?? ""
              }
            : {
                mode: "token",
                displayName: payload.alias,
                apiServer: payload.server ?? "",
                bearerToken: payload.token ?? "",
                labels: payload.labels?.map(parseLabel) ?? [],
                remark: payload.notes ?? ""
              };

        const { data } = await client.post<{ data: ClusterRecord }>("/clusters", body);
        return mapCluster(data.data);
      },
      {
        ...toSummary(mockClusters[0]),
        id: `cluster-${Date.now()}`,
        alias: payload.alias
      }
    );
  },

  updateCluster(id: string, payload: Partial<ClusterUpsertPayload>) {
    return fallback(
      async () => {
        const { data } = await client.patch<{ data: ClusterRecord }>(`/clusters/${id}`, {
          displayName: payload.alias,
          labels: payload.labels?.map(parseLabel) ?? [],
          remark: payload.notes ?? ""
        });
        return mapCluster(data.data);
      },
      {
        ...toSummary(mockClusters.find((cluster) => cluster.id === id) ?? mockClusters[0]),
        alias: payload.alias ?? "Updated Cluster"
      }
    );
  },

  recheckCluster(id: string) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: { cluster: ClusterRecord } }>(`/clusters/${id}/recheck`);
        return mapCluster(data.data.cluster);
      },
      toSummary(mockClusters.find((cluster) => cluster.id === id) ?? mockClusters[0])
    );
  },

  toggleCluster(id: string, enabled: boolean) {
    return fallback(
      async () => {
        const endpoint = enabled ? "enable" : "disable";
        const { data } = await client.post<{ data: ClusterRecord }>(
          `/clusters/${id}/${endpoint}`,
          {},
          {
            headers: {
              "X-MCM-Confirm": "true"
            }
          }
        );
        return mapCluster(data.data);
      },
      {
        ...toSummary(mockClusters.find((cluster) => cluster.id === id) ?? mockClusters[0]),
        status: enabled ? "online" : "disabled"
      }
    );
  },

  deleteCluster(id: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${id}`, {
          headers: {
            "X-MCM-Confirm": "true"
          }
        });
        return { success: true };
      },
      { success: true }
    );
  }
};

function parseLabel(input: string): { key: string; value: string } {
  const [key, value = ""] = input.split("=");
  return { key, value };
}
