import axios, {
  AxiosError,
  AxiosHeaders,
  type AxiosInstance,
  type AxiosRequestConfig
} from "axios";

import { useAppContextStore } from "../store/app-context";
import type { ApiEnvelope, ApiFailureEnvelope } from "../types/api";

export class ApiClientError extends Error {
  code: string;
  status?: number;
  details?: string;
  requestId?: string;

  constructor(message: string, options: { code: string; status?: number; details?: string; requestId?: string }) {
    super(message);
    this.name = "ApiClientError";
    this.code = options.code;
    this.status = options.status;
    this.details = options.details;
    this.requestId = options.requestId;
  }
}

const apiBaseUrl = import.meta.env.VITE_API_BASE_URL ?? "/api/v1";

const client = axios.create({
  baseURL: apiBaseUrl,
  timeout: 20000
});

client.interceptors.request.use((config) => {
  useAppContextStore.getState().startRequest();

  const { activeClusterId, activeNamespace } = useAppContextStore.getState();
  const headers = AxiosHeaders.from(config.headers ?? {});

  if (activeClusterId) {
    headers.set("X-MCM-Cluster", activeClusterId);
  }

  if (activeNamespace) {
    headers.set("X-MCM-Namespace", activeNamespace);
  }

  config.headers = headers;
  return config;
});

client.interceptors.response.use(
  (response) => {
    useAppContextStore.getState().finishRequest();
    return response;
  },
  (error) => {
    useAppContextStore.getState().finishRequest();

    const apiError = normalizeApiError(error);
    useAppContextStore.getState().pushFeedback({
      id: crypto.randomUUID(),
      status: "error",
      title: apiError.message,
      description: apiError.details
    });

    return Promise.reject(apiError);
  }
);

function normalizeApiError(error: unknown): ApiClientError {
  if (axios.isAxiosError(error)) {
    const responseData = error.response?.data as ApiFailureEnvelope | undefined;
    const requestId = error.response?.headers?.["x-request-id"] as string | undefined;

    return new ApiClientError(
      responseData?.error?.message ?? error.message ?? "Request failed",
      {
        code: responseData?.error?.code ?? "request_failed",
        status: error.response?.status,
        details: responseData?.error?.details,
        requestId
      }
    );
  }

  return new ApiClientError("Unexpected client error", {
    code: "unexpected_error"
  });
}

async function request<T>(config: AxiosRequestConfig): Promise<T> {
  const response = await client.request<ApiEnvelope<T>>(config);
  const payload = response.data;

  if (!payload.success) {
    throw new ApiClientError(payload.error.message, {
      code: payload.error.code,
      details: payload.error.details,
      requestId: payload.meta?.requestId,
      status: response.status
    });
  }

  return payload.data;
}

export const http = {
  client,
  get<T>(url: string, config?: AxiosRequestConfig) {
    return request<T>({ ...config, method: "GET", url });
  },
  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return request<T>({ ...config, method: "POST", url, data });
  },
  put<T>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return request<T>({ ...config, method: "PUT", url, data });
  },
  patch<T>(url: string, data?: unknown, config?: AxiosRequestConfig) {
    return request<T>({ ...config, method: "PATCH", url, data });
  },
  delete<T>(url: string, config?: AxiosRequestConfig) {
    return request<T>({ ...config, method: "DELETE", url });
  }
};

export type HttpClient = AxiosInstance;
export { AxiosError };
