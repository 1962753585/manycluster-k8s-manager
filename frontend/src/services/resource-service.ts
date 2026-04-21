import axios from "axios";

export type ServiceResource = {
  kind: "Service";
  name: string;
  namespace: string;
  type: string;
  clusterIP: string;
  externalIP: string;
  ports: string;
  createdAt: string;
};

export type ConfigResource = {
  kind: "ConfigMap" | "Secret";
  name: string;
  namespace: string;
  keys: number;
  createdAt: string;
  masked: boolean;
};

export type PVCResource = {
  kind: "PersistentVolumeClaim";
  name: string;
  namespace: string;
  status: string;
  capacity: string;
  storageClass: string;
  mountedPods: string[];
  createdAt: string;
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 10000
});

const mockServices: ServiceResource[] = [
  {
    kind: "Service",
    name: "pay-api",
    namespace: "payments",
    type: "ClusterIP",
    clusterIP: "10.96.12.8",
    externalIP: "-",
    ports: "80/TCP -> 8080",
    createdAt: "2026-04-16T09:21:00+08:00"
  }
];

const mockConfigs: ConfigResource[] = [
  {
    kind: "ConfigMap",
    name: "pay-api-env",
    namespace: "payments",
    keys: 8,
    createdAt: "2026-04-16T09:20:00+08:00",
    masked: false
  },
  {
    kind: "Secret",
    name: "pay-api-secret",
    namespace: "payments",
    keys: 4,
    createdAt: "2026-04-16T09:20:00+08:00",
    masked: true
  }
];

const mockPVCs: PVCResource[] = [
  {
    kind: "PersistentVolumeClaim",
    name: "mysql-data",
    namespace: "payments",
    status: "Bound",
    capacity: "50Gi",
    storageClass: "fast-ssd",
    mountedPods: ["mysql-0"],
    createdAt: "2026-03-11T12:00:00+08:00"
  }
];

async function fallback<T>(request: () => Promise<T>, mock: T): Promise<T> {
  try {
    return await request();
  } catch {
    return mock;
  }
}

export const resourceService = {
  listServices(clusterId?: string, namespace?: string) {
    if (!clusterId || !namespace) {
      return Promise.resolve(mockServices.filter((item) => (namespace ? item.namespace === namespace : true)));
    }
    return fallback(
      async () => {
        const { data } = await client.get<{ data: Array<Record<string, unknown>> }>(
          `/clusters/${clusterId}/namespaces/${namespace}/services`
        );
        return data.data.map((item) => ({
          kind: "Service" as const,
          name: String(item.name),
          namespace: String(item.namespace),
          type: String(item.type),
          clusterIP: String(item.clusterIP ?? "-"),
          externalIP: Array.isArray(item.externalIPs) ? item.externalIPs.join(", ") || "-" : "-",
          ports: Array.isArray(item.ports)
            ? item.ports
                .map((port) => {
                  const record = port as Record<string, unknown>;
                  return `${String(record.port ?? "-")}/${String(record.protocol ?? "TCP")}`;
                })
                .join(", ")
            : "-",
          createdAt: String(item.createdAt ?? "")
        }));
      },
      mockServices.filter((item) => (namespace ? item.namespace === namespace : true))
    );
  },

  listConfigs(clusterId?: string, namespace?: string) {
    if (!clusterId || !namespace) {
      return Promise.resolve(mockConfigs);
    }
    return fallback(
      async () => {
        const [configMaps, secrets] = await Promise.all([
          client.get<{ data: Array<{ name: string; namespace: string; dataKeys?: string[]; createdAt: string }> }>(
            `/clusters/${clusterId}/namespaces/${namespace}/configmaps`
          ),
          client.get<{ data: Array<{ name: string; namespace: string; dataKeys?: string[]; createdAt: string }> }>(
            `/clusters/${clusterId}/namespaces/${namespace}/secrets`
          )
        ]);

        return [
          ...configMaps.data.data.map((item) => ({
            kind: "ConfigMap" as const,
            name: item.name,
            namespace: item.namespace,
            keys: item.dataKeys?.length ?? 0,
            createdAt: item.createdAt,
            masked: false
          })),
          ...secrets.data.data.map((item) => ({
            kind: "Secret" as const,
            name: item.name,
            namespace: item.namespace,
            keys: item.dataKeys?.length ?? 0,
            createdAt: item.createdAt,
            masked: true
          }))
        ];
      },
      mockConfigs.filter((item) => (namespace ? item.namespace === namespace : true))
    );
  },

  listPVCs(clusterId?: string, namespace?: string) {
    if (!clusterId || !namespace) {
      return Promise.resolve(mockPVCs);
    }
    return fallback(
      async () => {
        const { data } = await client.get<{ data: Array<Record<string, unknown>> }>(
          `/clusters/${clusterId}/namespaces/${namespace}/pvcs`
        );
        return data.data.map((item) => ({
          kind: "PersistentVolumeClaim" as const,
          name: String(item.name),
          namespace: String(item.namespace),
          status: String(item.status),
          capacity: String(item.capacity ?? ""),
          storageClass: String(item.storageClass ?? ""),
          mountedPods: Array.isArray(item.pods) ? item.pods.map(String) : [],
          createdAt: String(item.createdAt ?? "")
        }));
      },
      mockPVCs.filter((item) => (namespace ? item.namespace === namespace : true))
    );
  }
};
