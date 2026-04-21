import { App as AntApp } from "antd";
import { useEffect } from "react";

import { useAppContextStore } from "../../../store/app-context";

export function OperationToastHost() {
  const { message } = AntApp.useApp();
  const feedback = useAppContextStore((state) => state.feedbackQueue[0]);
  const shiftFeedback = useAppContextStore((state) => state.shiftFeedback);

  useEffect(() => {
    if (!feedback) {
      return;
    }
    void message[feedback.status](feedback.title);
    shiftFeedback();
  }, [feedback, message, shiftFeedback]);

  return null;
}
