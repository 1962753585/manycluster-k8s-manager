import { ApartmentOutlined, AppstoreOutlined, ClusterOutlined, CodeOutlined, DatabaseOutlined } from "@ant-design/icons";
import { Navigate, Route, Routes } from "react-router-dom";

import { ClustersPage } from "../features/clusters/pages/ClustersPage";
import { NamespacesPage } from "../features/namespaces/pages/NamespacesPage";
import { ResourcesPage } from "../features/resources/pages/ResourcesPage";
import { WorkloadsPage } from "../features/workloads/pages/WorkloadsPage";
import { YamlCenterPage } from "../features/yaml/pages/YamlCenterPage";

type RouteIconKey =
  | "ApartmentOutlined"
  | "AppstoreOutlined"
  | "ClusterOutlined"
  | "CodeOutlined"
  | "DatabaseOutlined";

export type AppRouteMeta = {
  key: string;
  path: string;
  label: string;
  description: string;
  icon: RouteIconKey;
};

export const routeMenuItems: AppRouteMeta[] = [
  {
    key: "clusters",
    path: "/clusters",
    label: "Clusters",
    description: "Register, verify, and maintain connected Kubernetes clusters.",
    icon: "ClusterOutlined"
  },
  {
    key: "namespaces",
    path: "/namespaces",
    label: "Namespaces",
    description: "Manage namespace lifecycle and inspect capacity context.",
    icon: "ApartmentOutlined"
  },
  {
    key: "workloads",
    path: "/workloads",
    label: "Workloads",
    description: "Operate workloads, pods, logs, and rollout actions.",
    icon: "AppstoreOutlined"
  },
  {
    key: "resources",
    path: "/resources",
    label: "Resources",
    description: "Browse service, config, secret, and PVC resources.",
    icon: "DatabaseOutlined"
  },
  {
    key: "yaml",
    path: "/yaml",
    label: "YAML Center",
    description: "Apply, validate, format, import, and export resource YAML.",
    icon: "CodeOutlined"
  }
];

export function AppRouter() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/clusters" replace />} />
      <Route path="/clusters" element={<ClustersPage />} />
      <Route path="/namespaces" element={<NamespacesPage />} />
      <Route path="/workloads" element={<WorkloadsPage />} />
      <Route path="/resources" element={<ResourcesPage />} />
      <Route path="/yaml" element={<YamlCenterPage />} />
    </Routes>
  );
}
