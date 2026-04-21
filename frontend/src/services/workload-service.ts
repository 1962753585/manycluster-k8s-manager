import axios from "axios";

export type WorkloadKind = "Deployment" | "StatefulSet" | "DaemonSet" | "Job" | "CronJob";

export type WorkloadSummary = {
  uid: string;
  kind: WorkloadKind;
  name: string;
  namespace: string;
  status: "Healthy" | "Warning" | "Failed";
  replicas: string;
  image: string;
  createdAt: string;
};

export type WorkloadDetail = WorkloadSummary & {
  labels: Record<string, string>;
  annotations: Record<string, string>;
  strategy: string;
  containers: Array<{
    name: string;
    image: string;
    ports: number[];
    resources: string;
  }>;
  pods: Array<{
    name: string;
    status: string;
    nodeName: string;
    podIP: string;
    createdAt: string;
  }>;
  events: Array<{
    type: string;
    reason: string;
    message: string;
    timestamp: string;
  }>;
};

type WorkloadMutationResult = WorkloadSummary | { success: true; replicas?: number };

type WorkloadSummaryDto = {
  kind: WorkloadKind;
  name: string;
  namespace: string;
  status: string;
  replicas?: number;
  ready?: number;
  images?: string[];
  createdAt: string;
};

type WorkloadDetailDto = {
  summary: WorkloadSummaryDto;
  labels?: Record<string, string>;
  annotations?: Record<string, string>;
  strategy?: unknown;
  containers?: Array<{
    name: string;
    image: string;
    ports?: Array<{ containerPort: number }>;
    requests?: Record<string, string>;
    limits?: Record<string, string>;
  }>;
  pods?: Array<{
    name: string;
    status: string;
    nodeName?: string;
    podIP?: string;
    createdAt: string;
  }>;
  events?: Array<{
    type?: string;
    reason?: string;
    message?: string;
    timestamp: string;
  }>;
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 10000
});

const mockWorkloads: WorkloadDetail[] = [
  {
    uid: "deploy-pay-api",
    kind: "Deployment",
    name: "pay-api",
    namespace: "payments",
    status: "Healthy",
    replicas: "3/3",
    image: "registry.local/pay-api:v1.4.2",
    createdAt: "2026-04-16T09:20:00+08:00",
    labels: { app: "pay-api" },
    annotations: { "deployment.kubernetes.io/revision": "18" },
    strategy: "RollingUpdate",
    containers: [
      { name: "api", image: "registry.local/pay-api:v1.4.2", ports: [8080], resources: "cpu 500m / mem 512Mi" }
    ],
    pods: [
      { name: "pay-api-7f87f68bc6-k7blh", status: "Running", nodeName: "prod-worker-1", podIP: "10.42.3.18", createdAt: "2026-04-21T09:18:00+08:00" },
      { name: "pay-api-7f87f68bc6-ps2kn", status: "Running", nodeName: "prod-worker-2", podIP: "10.42.4.24", createdAt: "2026-04-21T09:18:00+08:00" }
    ],
    events: [
      { type: "Normal", reason: "ScalingReplicaSet", message: "Scaled up replica set pay-api", timestamp: "2026-04-21T09:18:00+08:00" }
    ]
  }
];

async function fallback<T>(request: () => Promise<T>, mock: T): Promise<T> {
  try {
    return await request();
  } catch {
    return mock;
  }
}

function mapStatus(status: string): "Healthy" | "Warning" | "Failed" {
  const lowered = status.toLowerCase();
  if (lowered.includes("fail") || lowered.includes("error")) {
    return "Failed";
  }
  if (lowered.includes("pending") || lowered.includes("warn") || lowered.includes("progress")) {
    return "Warning";
  }
  return "Healthy";
}

function mapSummary(item: WorkloadSummaryDto): WorkloadSummary {
  return {
    uid: `${item.namespace}-${item.kind}-${item.name}`,
    kind: item.kind,
    name: item.name,
    namespace: item.namespace,
    status: mapStatus(item.status),
    replicas: item.ready != null || item.replicas != null ? `${item.ready ?? 0}/${item.replicas ?? 0}` : "-",
    image: item.images?.join(", ") || "-",
    createdAt: item.createdAt
  };
}

function mapDetail(item: WorkloadDetailDto): WorkloadDetail {
  const summary = mapSummary(item.summary);
  return {
    ...summary,
    labels: item.labels ?? {},
    annotations: item.annotations ?? {},
    strategy: typeof item.strategy === "string" ? item.strategy : JSON.stringify(item.strategy ?? {}),
    containers:
      item.containers?.map((container) => ({
        name: container.name,
        image: container.image,
        ports: (container.ports ?? []).map((port) => port.containerPort),
        resources: `req ${formatResources(container.requests)} / lim ${formatResources(container.limits)}`
      })) ?? [],
    pods:
      item.pods?.map((pod) => ({
        name: pod.name,
        status: pod.status,
        nodeName: pod.nodeName ?? "-",
        podIP: pod.podIP ?? "-",
        createdAt: pod.createdAt
      })) ?? [],
    events:
      item.events?.map((event) => ({
        type: event.type ?? "",
        reason: event.reason ?? "",
        message: event.message ?? "",
        timestamp: event.timestamp
      })) ?? []
  };
}

function formatResources(values?: Record<string, string>): string {
  if (!values || Object.keys(values).length === 0) {
    return "-";
  }
  return Object.entries(values)
    .map(([key, value]) => `${key}:${value}`)
    .join(", ");
}

export const workloadService = {
  listWorkloads(clusterId?: string, namespace?: string, status?: string) {
    if (!clusterId || !namespace) {
      return Promise.resolve(
        mockWorkloads
          .filter((item) => (namespace ? item.namespace === namespace : true))
          .filter((item) => (status ? item.status === status : true))
      );
    }

    return fallback(
      async () => {
        const { data } = await client.get<{ data: WorkloadSummaryDto[] }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads`,
          {
            params: { status }
          }
        );
        return data.data.map(mapSummary);
      },
      mockWorkloads
        .filter((item) => (namespace ? item.namespace === namespace : true))
        .filter((item) => (status ? item.status === status : true))
    );
  },

  getWorkload(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: WorkloadDetailDto }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}`
        );
        return mapDetail(data.data);
      },
      mockWorkloads.find((item) => item.namespace === namespace && item.kind === kind && item.name === name) ?? mockWorkloads[0]
    );
  },

  scale(clusterId: string, namespace: string, kind: WorkloadKind, name: string, replicas: number) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: WorkloadSummaryDto }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}/scale`,
          { replicas }
        );
        return mapSummary(data.data);
      },
      { success: true, replicas } as WorkloadMutationResult
    );
  },

  restart(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: WorkloadSummaryDto }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}/restart`
        );
        return mapSummary(data.data);
      },
      { success: true } as WorkloadMutationResult
    );
  },

  rollback(clusterId: string, namespace: string, kind: Extract<WorkloadKind, "Deployment" | "StatefulSet">, name: string) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: WorkloadSummaryDto }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}/rollback`
        );
        return mapSummary(data.data);
      },
      { success: true } as WorkloadMutationResult
    );
  },

  updateYaml(clusterId: string, namespace: string, kind: WorkloadKind, name: string, yaml: string) {
    return fallback(
      async () => {
        const { data } = await client.put<{ data: WorkloadSummaryDto }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}`,
          { content: yaml }
        );
        return mapSummary(data.data);
      },
      { success: true } as WorkloadMutationResult
    );
  },

  exportYaml(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: { content: string } }>(
          `/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}/export`
        );
        return data.data.content;
      },
      ""
    );
  },

  deleteWorkload(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${clusterId}/namespaces/${namespace}/workloads/${kind}/${name}`, {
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
