import { useEffect, useRef } from "react";
import { useLocation } from "react-router-dom";

import { useAppContextStore } from "../store/app-context";

export function useContextRefresh() {
  const location = useLocation();
  const activeClusterId = useAppContextStore((state) => state.activeClusterId);
  const activeNamespace = useAppContextStore((state) => state.activeNamespace);
  const contextRefreshToken = useAppContextStore(
    (state) => state.contextRefreshToken
  );
  const bumpContextRefreshToken = useAppContextStore(
    (state) => state.bumpContextRefreshToken
  );
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const previousPathnameRef = useRef(location.pathname);
  const previousContextRef = useRef(
    `${activeClusterId ?? ""}:${activeNamespace ?? ""}`
  );

  useEffect(() => {
    if (previousPathnameRef.current !== location.pathname) {
      previousPathnameRef.current = location.pathname;
      setSearchTerm("");
      bumpContextRefreshToken();
    }
  }, [location.pathname, bumpContextRefreshToken, setSearchTerm]);

  useEffect(() => {
    const nextContext = `${activeClusterId ?? ""}:${activeNamespace ?? ""}`;
    if (previousContextRef.current !== nextContext) {
      previousContextRef.current = nextContext;
      setSearchTerm("");
    }
  }, [activeClusterId, activeNamespace, setSearchTerm]);

  return contextRefreshToken;
}
