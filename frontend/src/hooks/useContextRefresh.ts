import { useEffect } from "react";
import { useLocation } from "react-router-dom";

import { useAppContextStore } from "../store/app-context";

export function useContextRefresh() {
  const location = useLocation();
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const bumpContextRefreshToken = useAppContextStore((state) => state.bumpContextRefreshToken);

  useEffect(() => {
    bumpContextRefreshToken();
  }, [activeClusterId, activeNamespace, location.pathname, bumpContextRefreshToken]);
}
