import { App as AntApp, Button, Space, Tag } from "antd";
import { useEffect } from "react";

import { useAppContextStore } from "../../../store/app-context";

export function OperationToastHost() {
  const { message } = AntApp.useApp();
  const feedback = useAppContextStore((state) => state.feedbackQueue[0]);
  const shiftFeedback = useAppContextStore((state) => state.shiftFeedback);
  const openResult = useAppContextStore((state) => state.openResult);

  useEffect(() => {
    if (!feedback) {
      return;
    }

    void message.open({
      key: feedback.id,
      type: feedback.status,
      content: (
        <div style={{ maxWidth: 360 }}>
          <Space size={8} wrap>
            <strong>{feedback.title}</strong>
            <Tag bordered={false} color={feedback.status === "error" ? "error" : "processing"}>
              {feedback.status === "error" ? "Failed" : "Completed"}
            </Tag>
          </Space>
          {feedback.description ? (
            <div style={{ fontSize: 12, opacity: 0.8, marginTop: 4 }}>
              {feedback.description}
            </div>
          ) : null}
          {feedback.description ? (
            <div style={{ marginTop: 10 }}>
              <Button
                size="small"
                type="link"
                style={{ paddingInline: 0 }}
                onClick={() =>
                  openResult({
                    title: feedback.title,
                    description: feedback.description ?? feedback.title,
                    details: feedback.description
                  })
                }
              >
                View detail
              </Button>
            </div>
          ) : null}
        </div>
      ),
      duration: feedback.status === "error" ? 6 : 3
    });

    shiftFeedback();
  }, [feedback, message, openResult, shiftFeedback]);

  return null;
}
