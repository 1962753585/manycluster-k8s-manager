import axios from "axios";

export type PodDetail = {
  name: string;
  namespace: string;
  phase: string;
  nodeName: string;
  podIP: string;
  logs: string[];
  events: Array<{
    type: string;
    reason: string;
    message: string;
    timestamp: string;
  }>;
};

type PodDetailDto = {
  name: string;
  namespace: string;
  status: string;
  nodeName?: string;
  podIP?: string;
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

const mockPod: PodDetail = {
  name: "pay-api-7f87f68bc6-k7blh",
  namespace: "payments",
  phase: "Running",
  nodeName: "prod-worker-1",
  podIP: "10.42.3.18",
  logs: [
    "2026-04-21T09:18:14Z INFO starting pay-api",
    "2026-04-21T09:18:15Z INFO http server listening on :8080",
    "2026-04-21T09:19:27Z WARN retrying downstream call"
  ],
  events: [
    {
      type: "Normal",
      reason: "Pulled",
      message: "Container image pulled successfully",
      timestamp: "2026-04-21T09:18:11+08:00"
    }
  ]
};

async function fallback<T>(request: () => Promise<T>, mock: T): Promise<T> {
  try {
    return await request();
  } catch {
    return mock;
  }
}

export const podService = {
  getPod(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: PodDetailDto }>(
          `/clusters/${clusterId}/namespaces/${namespace}/pods/${name}`
        );
        return {
          name: data.data.name,
          namespace: data.data.namespace,
          phase: data.data.status,
          nodeName: data.data.nodeName ?? "-",
          podIP: data.data.podIP ?? "-",
          logs: [],
          events:
            data.data.events?.map((event) => ({
              type: event.type ?? "",
              reason: event.reason ?? "",
              message: event.message ?? "",
              timestamp: event.timestamp
            })) ?? []
        };
      },
      mockPod
    );
  },

  async streamLogs(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        const response = await fetch(
          `${import.meta.env.VITE_API_BASE_URL ?? "/api/v1"}/clusters/${clusterId}/namespaces/${namespace}/pods/${name}/logs`
        );
        const text = await response.text();
        return text
          .split("\n")
          .filter((line) => line.startsWith("data: "))
          .map((line) => line.slice(6));
      },
      mockPod.logs
    );
  }
};
