import {
  ApartmentOutlined,
  AppstoreOutlined,
  ClusterOutlined,
  CodeOutlined,
  DatabaseOutlined
} from "@ant-design/icons";
import { Menu, Typography } from "antd";
import { useMemo } from "react";
import { useLocation, useNavigate } from "react-router-dom";

import { routeMenuItems } from "../../router";

const iconMap = {
  ApartmentOutlined: <ApartmentOutlined />,
  AppstoreOutlined: <AppstoreOutlined />,
  ClusterOutlined: <ClusterOutlined />,
  CodeOutlined: <CodeOutlined />,
  DatabaseOutlined: <DatabaseOutlined />
};

export function AppShellSidebar() {
  const location = useLocation();
  const navigate = useNavigate();

  const selectedKeys = useMemo(() => {
    const match = routeMenuItems.find((item) => location.pathname.startsWith(item.path));
    return match ? [match.key] : [routeMenuItems[0].key];
  }, [location.pathname]);

  return (
    <div className="app-shell-sidebar">
      <div className="app-shell-brand">
        <Typography.Title level={5} style={{ color: "#fff", margin: 0 }}>
          ManyCluster
        </Typography.Title>
        <Typography.Text style={{ color: "rgba(255,255,255,0.65)" }}>
          MVP Console
        </Typography.Text>
      </div>
      <Menu
        mode="inline"
        selectedKeys={selectedKeys}
        theme="dark"
        style={{ background: "transparent", borderInlineEnd: "none" }}
        items={routeMenuItems.map((item) => ({
          key: item.key,
          icon: iconMap[item.icon],
          label: item.label,
          onClick: () => navigate(item.path)
        }))}
      />
    </div>
  );
}
