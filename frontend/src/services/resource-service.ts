import axios from "axios";

type MetadataMap = Record<string, string>;

export type ServicePort = {
  name?: string;
  protocol: string;
  port: number;
  targetPort: number;
  nodePort?: number;
};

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

export type ServiceDetail = ServiceResource & {
  selector: MetadataMap;
  labels: MetadataMap;
  annotations: MetadataMap;
  portsSpec: ServicePort[];
  endpoints: Array<{
    ip: string;
    nodeName?: string;
    targetRef?: {
      kind: string;
      name: string;
    };
  }>;
};

export type ConfigKind = "ConfigMap" | "Secret";

export type ConfigResource = {
  kind: ConfigKind;
  name: string;
  namespace: string;
  keys: number;
  createdAt: string;
  masked: boolean;
  type?: string;
};

export type ConfigDetail = ConfigResource & {
  labels: MetadataMap;
  annotations: MetadataMap;
  data: MetadataMap;
  binaryData?: MetadataMap;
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

export type PVCDetail = PVCResource & {
  accessModes: string[];
  volumeName?: string;
  boundPods: Array<{
    name: string;
    node?: string;
    status?: string;
  }>;
};

export type ServicePayload = {
  name: string;
  namespace: string;
  type: string;
  labels: MetadataMap;
  annotations: MetadataMap;
  selector: MetadataMap;
  ports: ServicePort[];
};

export type ConfigMapPayload = {
  name: string;
  namespace: string;
  labels: MetadataMap;
  annotations: MetadataMap;
  data: MetadataMap;
  binaryData?: MetadataMap;
};

export type SecretPayload = {
  name: string;
  namespace: string;
  type: string;
  labels: MetadataMap;
  annotations: MetadataMap;
  stringData: MetadataMap;
};

export type PVCPayload = {
  name: string;
  namespace: string;
  storageClassName?: string;
  accessModes: string[];
  requestedStorage: string;
  labels: MetadataMap;
  annotations: MetadataMap;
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
    masked: true,
    type: "Opaque"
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

function mapRecord(value: unknown): MetadataMap {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    return {};
  }

  return Object.entries(value as Record<string, unknown>).reduce<MetadataMap>((result, [key, entry]) => {
    result[key] = String(entry ?? "");
    return result;
  }, {});
}

function mapServicePorts(value: unknown): ServicePort[] {
  if (!Array.isArray(value)) {
    return [];
  }

  return value.map((item) => {
    const port = item as Record<string, unknown>;
    return {
      name: port.name ? String(port.name) : undefined,
      protocol: String(port.protocol ?? "TCP"),
      port: Number(port.port ?? 0),
      targetPort: Number(port.targetPort ?? port.port ?? 0),
      nodePort: port.nodePort ? Number(port.nodePort) : undefined
    };
  });
}

function formatPorts(ports: ServicePort[]): string {
  if (ports.length === 0) {
    return "-";
  }

  return ports
    .map((port) => {
      const target = port.targetPort && port.targetPort !== port.port ? ` -> ${port.targetPort}` : "";
      return `${port.port}/${port.protocol}${target}`;
    })
    .join(", ");
}

function mapServiceSummary(item: Record<string, unknown>): ServiceResource {
  const ports = mapServicePorts(item.ports);

  return {
    kind: "Service",
    name: String(item.name),
    namespace: String(item.namespace),
    type: String(item.type),
    clusterIP: String(item.clusterIP ?? "-"),
    externalIP: Array.isArray(item.externalIPs) ? item.externalIPs.map(String).join(", ") || "-" : "-",
    ports: formatPorts(ports),
    createdAt: String(item.createdAt ?? "")
  };
}

function mapServiceDetail(item: Record<string, unknown>): ServiceDetail {
  const summary = mapServiceSummary(item);
  return {
    ...summary,
    selector: mapRecord(item.selector),
    labels: mapRecord(item.labels),
    annotations: mapRecord(item.annotations),
    portsSpec: mapServicePorts(item.ports),
    endpoints: Array.isArray(item.endpoints)
      ? item.endpoints.map((entry) => {
          const endpoint = entry as Record<string, unknown>;
          const targetRefValue = endpoint.targetRef as Record<string, unknown> | undefined;
          return {
            ip: String(endpoint.ip ?? ""),
            nodeName: endpoint.nodeName ? String(endpoint.nodeName) : undefined,
            targetRef: targetRefValue
              ? {
                  kind: String(targetRefValue.kind ?? ""),
                  name: String(targetRefValue.name ?? "")
                }
              : undefined
          };
        })
      : []
  };
}

function mapConfigSummary(kind: ConfigKind, item: Record<string, unknown>): ConfigResource {
  const dataKeys = Array.isArray(item.dataKeys) ? item.dataKeys.length : 0;
  const binaryKeys = Array.isArray(item.binaryKeys) ? item.binaryKeys.length : 0;
  return {
    kind,
    name: String(item.name),
    namespace: String(item.namespace),
    keys: dataKeys + binaryKeys,
    createdAt: String(item.createdAt ?? ""),
    masked: kind === "Secret",
    type: item.type ? String(item.type) : undefined
  };
}

function mapConfigDetail(kind: ConfigKind, item: Record<string, unknown>): ConfigDetail {
  return {
    ...mapConfigSummary(kind, item),
    labels: mapRecord(item.labels),
    annotations: mapRecord(item.annotations),
    data: mapRecord(item.data),
    binaryData: kind === "ConfigMap" ? mapRecord(item.binaryData) : undefined
  };
}

function mapPVCSummary(item: Record<string, unknown>): PVCResource {
  return {
    kind: "PersistentVolumeClaim",
    name: String(item.name),
    namespace: String(item.namespace),
    status: String(item.status ?? ""),
    capacity: String(item.capacity ?? item.requestedStorage ?? ""),
    storageClass: String(item.storageClass ?? item.storageClassName ?? ""),
    mountedPods: Array.isArray(item.pods)
      ? item.pods.map(String)
      : Array.isArray(item.boundPods)
        ? item.boundPods.map((pod) => String((pod as Record<string, unknown>).name ?? ""))
        : [],
    createdAt: String(item.createdAt ?? "")
  };
}

function mapPVCDetail(item: Record<string, unknown>): PVCDetail {
  const summary = mapPVCSummary(item);
  return {
    ...summary,
    accessModes: Array.isArray(item.accessModes) ? item.accessModes.map(String) : [],
    volumeName: item.volumeName ? String(item.volumeName) : undefined,
    boundPods: Array.isArray(item.boundPods)
      ? item.boundPods.map((pod) => {
          const entry = pod as Record<string, unknown>;
          return {
            name: String(entry.name ?? ""),
            node: entry.node ? String(entry.node) : undefined,
            status: entry.status ? String(entry.status) : undefined
          };
        })
      : Array.isArray(item.pods)
        ? item.pods.map((podName) => ({ name: String(podName) }))
        : []
  };
}

function confirmHeaders() {
  return {
    headers: {
      "X-MCM-Confirm": "true"
    }
  };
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
        return data.data.map(mapServiceSummary);
      },
      mockServices.filter((item) => (namespace ? item.namespace === namespace : true))
    );
  },

  getService(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: Record<string, unknown> }>(
          `/clusters/${clusterId}/namespaces/${namespace}/services/${name}`
        );
        return mapServiceDetail(data.data);
      },
      {
        ...mockServices[0],
        selector: { app: "pay-api" },
        labels: { app: "pay-api" },
        annotations: {},
        portsSpec: [{ port: 80, targetPort: 8080, protocol: "TCP" }],
        endpoints: [{ ip: "10.42.1.12", nodeName: "worker-1", targetRef: { kind: "Pod", name: "pay-api-0" } }]
      } satisfies ServiceDetail
    );
  },

  upsertService(clusterId: string, payload: ServicePayload, existingName?: string) {
    return fallback(
      async () => {
        const method = existingName ? "put" : "post";
        const path = existingName
          ? `/clusters/${clusterId}/namespaces/${payload.namespace}/services/${existingName}`
          : `/clusters/${clusterId}/namespaces/${payload.namespace}/services`;
        const { data } = await client.request<{ data: Record<string, unknown> }>({
          method,
          url: path,
          data: payload
        });
        return mapServiceDetail(data.data);
      },
      {
        kind: "Service",
        name: payload.name,
        namespace: payload.namespace,
        type: payload.type,
        clusterIP: "-",
        externalIP: "-",
        ports: formatPorts(payload.ports),
        createdAt: new Date().toISOString(),
        selector: payload.selector,
        labels: payload.labels,
        annotations: payload.annotations,
        portsSpec: payload.ports,
        endpoints: []
      } satisfies ServiceDetail
    );
  },

  deleteService(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${clusterId}/namespaces/${namespace}/services/${name}`, confirmHeaders());
      },
      undefined
    );
  },

  listConfigs(clusterId?: string, namespace?: string) {
    if (!clusterId || !namespace) {
      return Promise.resolve(mockConfigs.filter((item) => (namespace ? item.namespace === namespace : true)));
    }

    return fallback(
      async () => {
        const [configMaps, secrets] = await Promise.all([
          client.get<{ data: Array<Record<string, unknown>> }>(
            `/clusters/${clusterId}/namespaces/${namespace}/configmaps`
          ),
          client.get<{ data: Array<Record<string, unknown>> }>(
            `/clusters/${clusterId}/namespaces/${namespace}/secrets`
          )
        ]);

        return [
          ...configMaps.data.data.map((item) => mapConfigSummary("ConfigMap", item)),
          ...secrets.data.data.map((item) => mapConfigSummary("Secret", item))
        ];
      },
      mockConfigs.filter((item) => (namespace ? item.namespace === namespace : true))
    );
  },

  getConfig(clusterId: string, namespace: string, kind: ConfigKind, name: string, reveal = false) {
    return fallback(
      async () => {
        const path = kind === "ConfigMap" ? "configmaps" : "secrets";
        const { data } = await client.get<{ data: Record<string, unknown> }>(
          `/clusters/${clusterId}/namespaces/${namespace}/${path}/${name}`,
          {
            params: kind === "Secret" ? { reveal } : undefined
          }
        );
        return mapConfigDetail(kind, data.data);
      },
      {
        ...(mockConfigs.find((item) => item.kind === kind && item.name === name) ?? mockConfigs[0]),
        labels: {},
        annotations: {},
        data: kind === "Secret" ? { password: reveal ? "c2VjcmV0" : "******" } : { APP_ENV: "prod" },
        binaryData: kind === "ConfigMap" ? {} : undefined
      } satisfies ConfigDetail
    );
  },

  upsertConfigMap(clusterId: string, payload: ConfigMapPayload) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: Record<string, unknown> }>(
          `/clusters/${clusterId}/namespaces/${payload.namespace}/configmaps`,
          payload
        );
        return mapConfigDetail("ConfigMap", data.data);
      },
      {
        kind: "ConfigMap",
        name: payload.name,
        namespace: payload.namespace,
        keys: Object.keys(payload.data).length + Object.keys(payload.binaryData ?? {}).length,
        createdAt: new Date().toISOString(),
        masked: false,
        labels: payload.labels,
        annotations: payload.annotations,
        data: payload.data,
        binaryData: payload.binaryData
      } satisfies ConfigDetail
    );
  },

  deleteConfigMap(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${clusterId}/namespaces/${namespace}/configmaps/${name}`, confirmHeaders());
      },
      undefined
    );
  },

  upsertSecret(clusterId: string, payload: SecretPayload) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: Record<string, unknown> }>(
          `/clusters/${clusterId}/namespaces/${payload.namespace}/secrets`,
          payload
        );
        return mapConfigDetail("Secret", data.data);
      },
      {
        kind: "Secret",
        name: payload.name,
        namespace: payload.namespace,
        keys: Object.keys(payload.stringData).length,
        createdAt: new Date().toISOString(),
        masked: true,
        type: payload.type,
        labels: payload.labels,
        annotations: payload.annotations,
        data: Object.fromEntries(Object.keys(payload.stringData).map((key) => [key, "******"]))
      } satisfies ConfigDetail
    );
  },

  deleteSecret(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${clusterId}/namespaces/${namespace}/secrets/${name}`, confirmHeaders());
      },
      undefined
    );
  },

  listPVCs(clusterId?: string, namespace?: string) {
    if (!clusterId || !namespace) {
      return Promise.resolve(mockPVCs.filter((item) => (namespace ? item.namespace === namespace : true)));
    }

    return fallback(
      async () => {
        const { data } = await client.get<{ data: Array<Record<string, unknown>> }>(
          `/clusters/${clusterId}/namespaces/${namespace}/pvcs`
        );
        return data.data.map(mapPVCSummary);
      },
      mockPVCs.filter((item) => (namespace ? item.namespace === namespace : true))
    );
  },

  getPVC(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: Record<string, unknown> }>(
          `/clusters/${clusterId}/namespaces/${namespace}/pvcs/${name}`
        );
        return mapPVCDetail(data.data);
      },
      {
        ...mockPVCs[0],
        accessModes: ["ReadWriteOnce"],
        volumeName: "pvc-1234",
        boundPods: [{ name: "mysql-0", node: "worker-1", status: "Running" }]
      } satisfies PVCDetail
    );
  },

  createPVC(clusterId: string, payload: PVCPayload) {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: Record<string, unknown> }>(
          `/clusters/${clusterId}/namespaces/${payload.namespace}/pvcs`,
          {
            name: payload.name,
            storageClassName: payload.storageClassName,
            accessModes: payload.accessModes,
            requestedStorage: payload.requestedStorage,
            labels: payload.labels,
            annotations: payload.annotations
          }
        );
        return mapPVCDetail(data.data);
      },
      {
        kind: "PersistentVolumeClaim",
        name: payload.name,
        namespace: payload.namespace,
        status: "Pending",
        capacity: payload.requestedStorage,
        storageClass: payload.storageClassName ?? "",
        mountedPods: [],
        createdAt: new Date().toISOString(),
        accessModes: payload.accessModes,
        boundPods: []
      } satisfies PVCDetail
    );
  },

  deletePVC(clusterId: string, namespace: string, name: string) {
    return fallback(
      async () => {
        await client.delete(`/clusters/${clusterId}/namespaces/${namespace}/pvcs/${name}`, confirmHeaders());
      },
      undefined
    );
  }
};
