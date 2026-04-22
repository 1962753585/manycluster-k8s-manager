import { useEffect, useMemo, useState } from "react";
import { Alert, App as AntApp, Form, Input, InputNumber, Modal, Space, Typography } from "antd";

import { useAsyncAction } from "../../../hooks/useAsyncAction";
import {
  workloadService,
  type WorkloadDetail
} from "../../../services/workload-service";
import { yamlService } from "../../../services/yaml-service";
import { YamlResourceEditorModal } from "../../../components/yaml/YamlResourceEditorModal";

export type WorkloadActionMode =
  | "scale"
  | "restart"
  | "rollback"
  | "yaml"
  | "delete";

type WorkloadActionModalsProps = {
  clusterId?: string;
  target?: WorkloadDetail;
  mode: WorkloadActionMode | null;
  onClose: () => void;
  onCompleted: (options?: { deleted?: boolean }) => void;
};

export function WorkloadActionModals({
  clusterId,
  target,
  mode,
  onClose,
  onCompleted
}: WorkloadActionModalsProps) {
  const { message } = AntApp.useApp();
  const { busy, run } = useAsyncAction();
  const [replicas, setReplicas] = useState(1);
  const [yamlContent, setYamlContent] = useState("");
  const [yamlLoading, setYamlLoading] = useState(false);
  const [deleteConfirmation, setDeleteConfirmation] = useState("");

  const targetLabel = useMemo(() => {
    if (!target) {
      return "";
    }
    return `${target.kind}/${target.name}`;
  }, [target]);

  useEffect(() => {
    if (!target) {
      return;
    }

    setReplicas(extractReplicaTarget(target.replicas));
    setDeleteConfirmation("");
  }, [target]);

  useEffect(() => {
    if (mode !== "yaml" || !target || !clusterId) {
      return;
    }

    setYamlLoading(true);
    void workloadService
      .exportYaml(clusterId, target.namespace, target.kind, target.name)
      .then((content) => setYamlContent(content))
      .catch((err) => {
        setYamlContent("");
        void message.warning(
          err instanceof Error
            ? err.message
            : `Failed to load YAML for ${targetLabel}`
        );
      })
      .finally(() => setYamlLoading(false));
  }, [clusterId, message, mode, target, targetLabel]);

  if (!target || !mode) {
    return null;
  }

  const currentTarget: WorkloadDetail = target;

  return (
    <>
      <Modal
        destroyOnClose
        title={`Scale ${targetLabel}`}
        open={mode === "scale"}
        confirmLoading={busy}
        onCancel={onClose}
        onOk={() => void handleScale()}
      >
        <Space direction="vertical" size="middle" style={{ width: "100%" }}>
          <TargetNotice target={targetLabel} />
          <Typography.Text>
            Current replica summary: {currentTarget.replicas}
          </Typography.Text>
          <InputNumber
            min={0}
            value={replicas}
            onChange={(value) => setReplicas(value ?? 0)}
            style={{ width: "100%" }}
          />
        </Space>
      </Modal>

      <Modal
        destroyOnClose
        title={`Restart ${targetLabel}`}
        open={mode === "restart"}
        confirmLoading={busy}
        onCancel={onClose}
        onOk={() => void handleRestart()}
      >
        <Space direction="vertical" size="middle" style={{ width: "100%" }}>
          <TargetNotice target={targetLabel} />
          <Typography.Text>
            This submits a rollout restart request to the current workload.
          </Typography.Text>
        </Space>
      </Modal>

      <Modal
        destroyOnClose
        title={`Rollback ${targetLabel}`}
        open={mode === "rollback"}
        okButtonProps={{
          disabled:
            currentTarget.kind !== "Deployment" &&
            currentTarget.kind !== "StatefulSet"
        }}
        confirmLoading={busy}
        onCancel={onClose}
        onOk={() => void handleRollback()}
      >
        <Space direction="vertical" size="middle" style={{ width: "100%" }}>
          <TargetNotice target={targetLabel} />
          <Typography.Text>
            Rollback is currently only supported for Deployment and StatefulSet.
          </Typography.Text>
        </Space>
      </Modal>

      <YamlResourceEditorModal
        open={mode === "yaml"}
        title={`Edit YAML: ${targetLabel}`}
        description={targetLabel}
        value={yamlContent}
        busy={busy}
        loading={yamlLoading}
        onChange={setYamlContent}
        onFormat={() => setYamlContent(yamlService.formatYaml(yamlContent))}
        onCancel={onClose}
        onSubmit={() => void handleYamlUpdate()}
      />

      <Modal
        destroyOnClose
        title={`Delete ${targetLabel}`}
        open={mode === "delete"}
        okText="Delete workload"
        okButtonProps={{
          danger: true,
          disabled: deleteConfirmation.trim() !== targetLabel
        }}
        confirmLoading={busy}
        onCancel={onClose}
        onOk={() => void handleDelete()}
      >
        <Space direction="vertical" size="middle" style={{ width: "100%" }}>
          <Alert
            type="warning"
            showIcon
            message="Explicit confirmation required"
            description={`Type ${targetLabel} to confirm deletion.`}
          />
          <Form layout="vertical">
            <Form.Item
              label="Confirmation"
              extra="The workload resource will be deleted from the active namespace."
            >
              <Input
                value={deleteConfirmation}
                onChange={(event) => setDeleteConfirmation(event.target.value)}
                placeholder={targetLabel}
              />
            </Form.Item>
          </Form>
        </Space>
      </Modal>
    </>
  );

  async function handleScale() {
    if (!clusterId) {
      return;
    }
    const nextTarget = currentTarget;

    await run(
      () =>
        workloadService.scale(
          clusterId,
          nextTarget.namespace,
          nextTarget.kind,
          nextTarget.name,
          replicas
        ),
      {
        successTitle: `Scaled ${targetLabel} to ${replicas}`,
        successDescription: "Replica update request was submitted.",
        refreshOnSuccess: true
      }
    );
    onClose();
    onCompleted();
  }

  async function handleRestart() {
    if (!clusterId) {
      return;
    }
    const nextTarget = currentTarget;

    await run(
      () =>
        workloadService.restart(
          clusterId,
          nextTarget.namespace,
          nextTarget.kind,
          nextTarget.name
        ),
      {
        successTitle: `Restarted ${targetLabel}`,
        successDescription: "A rollout restart request was submitted.",
        refreshOnSuccess: true
      }
    );
    onClose();
    onCompleted();
  }

  async function handleRollback() {
    const nextTarget = currentTarget;
    if (
      !clusterId ||
      (nextTarget.kind !== "Deployment" &&
        nextTarget.kind !== "StatefulSet")
    ) {
      return;
    }
    const rollbackKind = nextTarget.kind;

    await run(
      () =>
        workloadService.rollback(
          clusterId,
          nextTarget.namespace,
          rollbackKind,
          nextTarget.name
        ),
      {
        successTitle: `Rolled back ${targetLabel}`,
        successDescription: "A rollback request was submitted.",
        refreshOnSuccess: true
      }
    );
    onClose();
    onCompleted();
  }

  async function handleYamlUpdate() {
    if (!clusterId) {
      return;
    }
    const nextTarget = currentTarget;

    await run(
      () =>
        workloadService.updateYaml(
          clusterId,
          nextTarget.namespace,
          nextTarget.kind,
          nextTarget.name,
          yamlContent
        ),
      {
        successTitle: `Updated ${targetLabel}`,
        successDescription: "The YAML update request was submitted.",
        refreshOnSuccess: true
      }
    );
    onClose();
    onCompleted();
  }

  async function handleDelete() {
    if (!clusterId || deleteConfirmation.trim() !== targetLabel) {
      return;
    }
    const nextTarget = currentTarget;

    await run(
      () =>
        workloadService.deleteWorkload(
          clusterId,
          nextTarget.namespace,
          nextTarget.kind,
          nextTarget.name
        ),
      {
        successTitle: `Deleted ${targetLabel}`,
        successDescription: "The delete request was accepted.",
        refreshOnSuccess: true
      }
    );
    onClose();
    onCompleted({ deleted: true });
  }
}

function TargetNotice({ target }: { target: string }) {
  return (
    <Alert
      type="info"
      showIcon
      message="Target workload"
      description={target}
    />
  );
}

function extractReplicaTarget(value: string) {
  const first = value.split("/")[0];
  const parsed = Number(first);
  return Number.isFinite(parsed) ? parsed : 1;
}
