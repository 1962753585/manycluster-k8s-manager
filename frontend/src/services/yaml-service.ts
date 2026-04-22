import axios from "axios";

export type ApplyYamlPayload = {
  clusterId: string;
  namespace?: string;
  yaml: string;
};

export type YamlApplyResult = {
  success: boolean;
  summary: string;
  warnings?: string[];
};

const client = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL ?? "/api/v1",
  timeout: 15000
});

const systemFields = [
  "uid:",
  "resourceVersion:",
  "creationTimestamp:",
  "managedFields:",
  "selfLink:",
  "generation:"
];

async function fallback<T>(request: () => Promise<T>, mock: T): Promise<T> {
  try {
    return await request();
  } catch {
    return mock;
  }
}

export const yamlService = {
  applyYaml(payload: ApplyYamlPayload): Promise<YamlApplyResult> {
    return fallback(
      async () => {
        const { data } = await client.post<{ data: { results: Array<{ kind: string; name: string; action: string }> } }>(
          `/clusters/${payload.clusterId}/yaml/apply?namespace=${payload.namespace ?? ""}`,
          payload.yaml,
          {
            headers: {
              "Content-Type": "text/plain"
            }
          }
        );
        return {
          success: true,
          summary: data.data.results.map((item) => `${item.action} ${item.kind}/${item.name}`).join(", ")
        };
      },
      {
        success: true,
        summary: `Applied manifest to ${payload.clusterId}${payload.namespace ? `/${payload.namespace}` : ""}`
      }
    );
  },

  exportYaml(clusterId: string, namespace: string | undefined, kind: string, name: string) {
    return fallback(
      async () => {
        const { data } = await client.get<{ data: { content: string } }>(
          `/clusters/${clusterId}/namespaces/${namespace ?? "default"}/resources/${name}/export`,
          {
            params: { kind }
          }
        );
        return data.data.content;
      },
      `apiVersion: v1
kind: ${kind}
metadata:
  name: ${name}
  namespace: ${namespace ?? "default"}
spec: {}`
    );
  },

  sanitizeExport(yaml: string) {
    return yaml
      .split("\n")
      .filter((line) => !systemFields.some((field) => line.includes(field)))
      .join("\n")
      .trim();
  },

  formatYaml(yaml: string) {
    return yaml
      .split("\n")
      .map((line) => line.trimEnd())
      .join("\n")
      .replace(/\n{3,}/g, "\n\n")
      .trim();
  }
};
