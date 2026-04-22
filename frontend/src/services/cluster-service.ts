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

export const clusterService = {
  async listClusters() {
    const { data } = await client.get<{ data: ClusterRecord[] | null }>(
      "/clusters"
    );
    return (data.data ?? []).map(mapCluster);
  },

  async getClusterOverview(id: string) {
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
      resourceCounts: Object.entries(payload.resourceSummary ?? {}).map(
        ([kind, count]) => ({
          kind,
          count
        })
      )
    };
  },

  async createCluster(payload: ClusterUpsertPayload) {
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
            token: payload.token ?? "",
            labels: payload.labels?.map(parseLabel) ?? [],
            remark: payload.notes ?? ""
          };

    const { data } = await client.post<{ data: ClusterRecord }>("/clusters", body);
    return mapCluster(data.data);
  },

  async updateCluster(id: string, payload: Partial<ClusterUpsertPayload>) {
    const { data } = await client.patch<{ data: ClusterRecord }>(
      `/clusters/${id}`,
      {
        displayName: payload.alias,
        labels: payload.labels?.map(parseLabel) ?? [],
        remark: payload.notes ?? ""
      }
    );
    return mapCluster(data.data);
  },

  async recheckCluster(id: string) {
    const { data } = await client.post<{ data: { cluster: ClusterRecord } }>(
      `/clusters/${id}/recheck`
    );
    return mapCluster(data.data.cluster);
  },

  async toggleCluster(id: string, enabled: boolean) {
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

  async deleteCluster(id: string) {
    await client.delete(`/clusters/${id}`, {
      headers: {
        "X-MCM-Confirm": "true"
      }
    });
    return { success: true };
  }
};

function parseLabel(input: string): { key: string; value: string } {
  const [key, value = ""] = input.split("=");
  return { key, value };
}
