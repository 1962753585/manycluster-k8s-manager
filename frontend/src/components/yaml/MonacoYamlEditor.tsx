import { YamlEditorCard } from "./YamlEditorCard";

type MonacoYamlEditorProps = {
  title: string;
  value: string;
  onChange: (value: string) => void;
  onFormat?: () => void;
  extra?: React.ReactNode;
  disabled?: boolean;
};

export function MonacoYamlEditor(props: MonacoYamlEditorProps) {
  return <YamlEditorCard {...props} />;
}
