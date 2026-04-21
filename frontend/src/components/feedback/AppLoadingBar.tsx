import { Progress } from "antd";

import { useAppContextStore } from "../../store/app-context";

export function AppLoadingBar() {
  const isBusy = useAppContextStore((state) => state.pendingRequests > 0);

  return (
    <div className={`app-loading-bar ${isBusy ? "is-active" : ""}`}>
      {isBusy ? (
        <Progress
          percent={100}
          showInfo={false}
          size="small"
          status="active"
          strokeColor="#1565c0"
        />
      ) : null}
    </div>
  );
}
