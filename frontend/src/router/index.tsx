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
    label: "集群",
    description: "接入、校验并维护已连接的 Kubernetes 集群。",
    icon: "ClusterOutlined"
  },
  {
    key: "namespaces",
    path: "/namespaces",
    label: "命名空间",
    description: "管理命名空间生命周期并查看资源上下文。",
    icon: "ApartmentOutlined"
  },
  {
    key: "workloads",
    path: "/workloads",
    label: "工作负载",
    description: "统一操作工作负载、Pod、日志和发布动作。",
    icon: "AppstoreOutlined"
  },
  {
    key: "resources",
    path: "/resources",
    label: "资源",
    description: "浏览 Service、配置、Secret 和 PVC 资源。",
    icon: "DatabaseOutlined"
  },
  {
    key: "yaml",
    path: "/yaml",
    label: "YAML 中心",
    description: "应用、校验、格式化、导入和导出资源 YAML。",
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
