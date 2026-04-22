export type YamlDocumentSummary = {
  index: number;
  apiVersion?: string;
  kind?: string;
  name?: string;
  namespace?: string;
  empty: boolean;
};

export type YamlValidationIssue = {
  level: "error" | "warning";
  message: string;
};

export type YamlValidationReport = {
  isValid: boolean;
  documents: YamlDocumentSummary[];
  issues: YamlValidationIssue[];
};

const yamlKeyPattern =
  /^(\s*)(apiVersion|kind|metadata|name|namespace)\s*:\s*(.+?)\s*$/;

export function validateYamlManifest(source: string): YamlValidationReport {
  const trimmed = source.trim();
  if (!trimmed) {
    return {
      isValid: false,
      documents: [],
      issues: [{ level: "error", message: "YAML content is empty." }]
    };
  }

  const documents = splitDocuments(source).map((document, index) =>
    summarizeDocument(document, index)
  );
  const issues: YamlValidationIssue[] = [];

  documents.forEach((document) => {
    if (document.empty) {
      issues.push({
        level: "warning",
        message: `Document ${document.index} is empty and will be ignored by apply.`
      });
      return;
    }

    if (!document.apiVersion) {
      issues.push({
        level: "error",
        message: `Document ${document.index} is missing apiVersion.`
      });
    }

    if (!document.kind) {
      issues.push({
        level: "error",
        message: `Document ${document.index} is missing kind.`
      });
    }

    if (!document.name) {
      issues.push({
        level: "error",
        message: `Document ${document.index} is missing metadata.name.`
      });
    }
  });

  return {
    isValid: issues.every((issue) => issue.level !== "error"),
    documents,
    issues
  };
}

function splitDocuments(source: string) {
  return source
    .split(/^---\s*$/m)
    .map((item) => item.trim())
    .filter((item, index, collection) => item || collection.length === 1);
}

function summarizeDocument(source: string, index: number): YamlDocumentSummary {
  if (!source.trim()) {
    return { index: index + 1, empty: true };
  }

  let apiVersion: string | undefined;
  let kind: string | undefined;
  let name: string | undefined;
  let namespace: string | undefined;
  let insideMetadata = false;
  let metadataIndent = 0;

  for (const line of source.split("\n")) {
    const matched = line.match(yamlKeyPattern);
    if (!matched) {
      const currentIndent = line.match(/^(\s*)/)?.[1].length ?? 0;
      if (insideMetadata && line.trim() && currentIndent <= metadataIndent) {
        insideMetadata = false;
      }
      continue;
    }

    const [, indent, key, rawValue] = matched;
    const value = stripInlineComment(rawValue);
    const currentIndent = indent.length;

    if (key === "apiVersion" && currentIndent === 0) {
      apiVersion = value;
      continue;
    }

    if (key === "kind" && currentIndent === 0) {
      kind = value;
      continue;
    }

    if (key === "metadata" && currentIndent === 0) {
      insideMetadata = true;
      metadataIndent = currentIndent;
      continue;
    }

    if (!insideMetadata) {
      continue;
    }

    if (key === "name" && currentIndent > metadataIndent) {
      name = value;
    }

    if (key === "namespace" && currentIndent > metadataIndent) {
      namespace = value;
    }
  }

  return {
    index: index + 1,
    apiVersion,
    kind,
    name,
    namespace,
    empty: false
  };
}

function stripInlineComment(value: string) {
  return value.replace(/\s+#.*$/, "").trim().replace(/^['"]|['"]$/g, "");
}
