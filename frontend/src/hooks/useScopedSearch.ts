import { useEffect, useMemo, useRef } from "react";
import { useLocation } from "react-router-dom";

import { useAppContextStore } from "../store/app-context";

export function useScopedSearch(scopeKey: string) {
  const location = useLocation();
  const searchTerm = useAppContextStore((state) => state.searchTerm);
  const setSearchTerm = useAppContextStore((state) => state.setSearchTerm);
  const scopeRef = useRef(`${location.pathname}:${scopeKey}`);

  useEffect(() => {
    const nextScope = `${location.pathname}:${scopeKey}`;
    if (scopeRef.current !== nextScope) {
      scopeRef.current = nextScope;
      setSearchTerm("");
    }
  }, [location.pathname, scopeKey, setSearchTerm]);

  return useMemo(
    () => ({
      searchTerm,
      setSearchTerm,
      normalizedSearchTerm: searchTerm.trim().toLowerCase(),
      hasSearch: searchTerm.trim().length > 0
    }),
    [searchTerm, setSearchTerm]
  );
}
