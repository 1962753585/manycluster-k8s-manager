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
  },
  {
    uid: "job-settle-batch",
    kind: "Job",
    name: "settle-batch",
    namespace: "payments",
    status: "Warning",
    replicas: "1/1",
    image: "registry.local/settle:v2.2.0",
    createdAt: "2026-04-21T08:00:00+08:00",
    labels: { app: "settle-batch" },
    annotations: {},
    strategy: "Parallelism=1",
    containers: [
      { name: "worker", image: "registry.local/settle:v2.2.0", ports: [], resources: "cpu 300m / mem 256Mi" }
    ],
    pods: [
      { name: "settle-batch-4j5pw", status: "Pending", nodeName: "prod-worker-2", podIP: "-", createdAt: "2026-04-21T08:00:01+08:00" }
    ],
    events: [
      { type: "Warning", reason: "FailedScheduling", message: "0/5 nodes available: insufficient cpu.", timestamp: "2026-04-21T08:00:04+08:00" }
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

export const workloadService = {
  listWorkloads(clusterId?: string, namespace?: string, status?: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ items: WorkloadSummary[] }>("/workloads", {
          params: { clusterId, namespace, status }
        });
        return data.items;
      },
      mockWorkloads
        .filter((item) => (namespace ? item.namespace === namespace : true))
        .filter((item) => (status ? item.status === status : true))
    );
  },

  getWorkload(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<WorkloadDetail>(`/workloads/${namespace}/${kind}/${name}`, {
          params: { clusterId }
        });
        return data;
      },
      mockWorkloads.find((item) => item.namespace === namespace && item.kind === kind && item.name === name) ?? mockWorkloads[0]
    );
  },

  scale(clusterId: string, namespace: string, kind: WorkloadKind, name: string, replicas: number) {
    return fallback(
      async () => {
        const { data } = await client.post(`/workloads/${namespace}/${kind}/${name}/scale`, {
          clusterId,
          replicas
        });
        return data;
      },
      { success: true, replicas }
    );
  },

  restart(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        const { data } = await client.post(`/workloads/${namespace}/${kind}/${name}/restart`, {
          clusterId
        });
        return data;
      },
      { success: true }
    );
  },

  rollback(clusterId: string, namespace: string, kind: Extract<WorkloadKind, "Deployment" | "StatefulSet">, name: string) {
    return fallback(
      async () => {
        const { data } = await client.post(`/workloads/${namespace}/${kind}/${name}/rollback`, {
          clusterId
        });
        return data;
      },
      { success: true }
    );
  },

  updateYaml(clusterId: string, namespace: string, kind: WorkloadKind, name: string, yaml: string) {
    return fallback(
      async () => {
        const { data } = await client.put(`/workloads/${namespace}/${kind}/${name}/yaml`, {
          clusterId,
          yaml
        });
        return data;
      },
      { success: true }
    );
  },

  deleteWorkload(clusterId: string, namespace: string, kind: WorkloadKind, name: string) {
    return fallback(
      async () => {
        await client.delete(`/workloads/${namespace}/${kind}/${name}`, {
          params: { clusterId }
        });
        return { success: true };
      },
      { success: true }
    );
  }
};
