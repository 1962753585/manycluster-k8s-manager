import axios from "axios";

export type NamespaceSummary = {
  name: string;
  status: "Active" | "Terminating";
  labels: Record<string, string>;
  annotations: Record<string, string>;
  podCount: number;
  serviceCount: number;
  configMapCount: number;
  quota?: {
    cpu: string;
    memory: string;
    usedCpu: string;
    usedMemory: string;
  };
  createdAt: string;
};

type NamespaceSummaryResponse = Omit<NamespaceSummary, "labels" | "annotations"> & {
  labels?: Record<string, string> | null;
  annotations?: Record<string, string> | null;
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 8000
});

const mockNamespaces: NamespaceSummary[] = [
  {
    name: "default",
    status: "Active",
    labels: { owner: "platform" },
    annotations: { "field.cattle.io/projectId": "p-demo" },
    podCount: 9,
    serviceCount: 4,
    configMapCount: 6,
    quota: {
      cpu: "8",
      memory: "16Gi",
      usedCpu: "2.3",
      usedMemory: "4.6Gi"
    },
    createdAt: "2026-03-01T10:00:00+08:00"
  },
  {
    name: "payments",
    status: "Active",
    labels: { team: "payments", env: "prod" },
    annotations: {},
    podCount: 16,
    serviceCount: 5,
    configMapCount: 11,
    quota: {
      cpu: "24",
      memory: "64Gi",
      usedCpu: "10.4",
      usedMemory: "27Gi"
    },
    createdAt: "2026-01-11T09:30:00+08:00"
  }
];

async function fallback<T>(request: () => Promise<T>, mock: T): Promise<T> {
  try {
    return await request();
  } catch {
    return mock;
  }
}

function normalizeNamespaceSummary(item: NamespaceSummaryResponse): NamespaceSummary {
  return {
    ...item,
    labels: item.labels ?? {},
    annotations: item.annotations ?? {}
  };
}

export const namespaceService = {
  listNamespaces(clusterId?: string) {
    if (!clusterId) {
      return Promise.resolve([]);
    }
    return fallback(
      async () => {
        const { data } = await client.get<{ data: NamespaceSummaryResponse[] }>(
          `/clusters/${clusterId}/namespaces`
        );
        return data.data.map(normalizeNamespaceSummary);
      },
      mockNamespaces
    );
  },

  createNamespace(clusterId: string, payload: Pick<NamespaceSummary, "name" | "labels" | "annotations">) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: NamespaceSummaryResponse }>(
          `/clusters/${clusterId}/namespaces`,
          payload
        );
        return normalizeNamespaceSummary(data.data);
      },
      {
        ...mockNamespaces[0],
        name: payload.name,
        labels: payload.labels,
        annotations: payload.annotations
      }
    );
  },

  updateNamespace(clusterId: string, name: string, payload: Pick<NamespaceSummary, "labels" | "annotations">) {
    return fallback(
      async () => {
        const { data } = await client.patch<{ data: NamespaceSummaryResponse }>(
          `/clusters/${clusterId}/namespaces/${name}`,
          payload
        );
        return normalizeNamespaceSummary(data.data);
      },
      {
        ...(mockNamespaces.find((namespace) => namespace.name === name) ?? mockNamespaces[0]),
        labels: payload.labels,
        annotations: payload.annotations
      }
    );
  },

  deleteNamespace(clusterId: string, name: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${clusterId}/namespaces/${name}`, {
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
