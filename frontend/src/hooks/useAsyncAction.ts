import { useState } from "react";

import { useAppContextStore } from "../store/app-context";

type RunFeedbackOptions<TResult> = {
  successTitle?: string | ((result: TResult) => string);
  successDescription?: string | ((result: TResult) => string | undefined);
  resultTitle?: string | ((result: TResult) => string);
  resultDescription?: string | ((result: TResult) => string);
  resultDetails?: string | ((result: TResult) => string | undefined);
  refreshOnSuccess?: boolean;
  errorTitle?: string;
  errorDescription?: string;
};

export function useAsyncAction() {
  const [busy, setBusy] = useState(false);
  const pushFeedback = useAppContextStore((state) => state.pushFeedback);
  const openResult = useAppContextStore((state) => state.openResult);
  const startRequest = useAppContextStore((state) => state.startRequest);
  const finishRequest = useAppContextStore((state) => state.finishRequest);
  const bumpContextRefreshToken = useAppContextStore(
    (state) => state.bumpContextRefreshToken
  );

  async function run<TResult>(
    action: () => Promise<TResult>,
    options?: RunFeedbackOptions<TResult>
  ): Promise<TResult> {
    setBusy(true);
    startRequest();
    try {
      const result = await action();
      if (options?.successTitle) {
        pushFeedback({
          id: crypto.randomUUID(),
          status: "success",
          title: resolveMessage(options.successTitle, result),
          description: resolveOptionalMessage(
            options.successDescription,
            result
          )
        });
      }
      if (options?.resultTitle && options?.resultDescription) {
        openResult({
          title: resolveMessage(options.resultTitle, result),
          description: resolveMessage(options.resultDescription, result),
          details: resolveOptionalMessage(options.resultDetails, result)
        });
      }
      if (options?.refreshOnSuccess) {
        bumpContextRefreshToken();
      }
      return result;
    } catch (error) {
      pushFeedback({
        id: crypto.randomUUID(),
        status: "error",
        title: options?.errorTitle ?? "操作失败",
        description:
          options?.errorDescription ??
          (error instanceof Error ? error.message : "发生了未预期错误")
      });
      throw error;
    } finally {
      finishRequest();
      setBusy(false);
    }
  }

  return { busy, run };
}

function resolveMessage<TResult>(
  value: string | ((result: TResult) => string),
  result: TResult
) {
  return typeof value === "function" ? value(result) : value;
}

function resolveOptionalMessage<TResult>(
  value: string | ((result: TResult) => string | undefined) | undefined,
  result: TResult
) {
  if (!value) {
    return undefined;
  }
  return typeof value === "function" ? value(result) : value;
}
