export type ApiMeta = {
  requestId?: string;
  timestamp?: string;
};

export type ApiSuccessEnvelope<T> = {
  success: true;
  data: T;
  message?: string;
  meta?: ApiMeta;
};

export type ApiFailureEnvelope = {
  success: false;
  error: {
    code: string;
    message: string;
    details?: string;
  };
  meta?: ApiMeta;
};

export type ApiEnvelope<T> = ApiSuccessEnvelope<T> | ApiFailureEnvelope;

export type ClusterSummary = {
  id: string;
  alias: string;
  status: "online" | "offline" | "unknown";
  version?: string;
  nodeCount?: number;
  namespaceCount?: number;
  labels: string[];
  disabled: boolean;
};

export type NamespaceSummary = {
  name: string;
  status: "active" | "terminating" | "unknown";
  podCount?: number;
  deploymentCount?: number;
};

export type PaginatedResult<T> = {
  items: T[];
  total: number;
};

export type SelectOptionDto = {
  label: string;
  value: string;
  disabled?: boolean;
};
