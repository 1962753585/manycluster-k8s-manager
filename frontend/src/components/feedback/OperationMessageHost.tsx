import { App as AntApp } from "antd";
import { useEffect } from "react";

import { useAppContextStore } from "../../store/app-context";

export function OperationMessageHost() {
  const { message } = AntApp.useApp();
  const nextMessage = useAppContextStore((state) => state.feedbackQueue[0]);
  const shiftFeedback = useAppContextStore((state) => state.shiftFeedback);

  useEffect(() => {
    if (!nextMessage) {
      return;
    }

    void message.open({
      type: nextMessage.status,
      content: nextMessage.title,
      duration: nextMessage.status === "error" ? 5 : 3
    });

    shiftFeedback();
  }, [message, nextMessage, shiftFeedback]);

  return null;
}
