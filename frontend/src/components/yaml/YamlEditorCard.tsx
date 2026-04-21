import Editor from "@monaco-editor/react";
import { Button, Card, Flex } from "antd";

type Props = {
  title: string;
  value: string;
  onChange: (value: string) => void;
  onFormat?: () => void;
  extra?: React.ReactNode;
  disabled?: boolean;
};

export function YamlEditorCard({ title, value, onChange, onFormat, extra, disabled }: Props) {
  return (
    <Card
      title={title}
      extra={
        <Flex gap={8}>
          {extra}
          {onFormat ? <Button onClick={onFormat}>Format</Button> : null}
        </Flex>
      }
    >
      <Editor
        height="520px"
        defaultLanguage="yaml"
        language="yaml"
        value={value}
        onChange={(nextValue) => onChange(nextValue ?? "")}
        onMount={(editor, monaco) => {
          monaco.editor.defineTheme("mcm-yaml", {
            base: "vs-dark",
            inherit: true,
            rules: [],
            colors: {
              "editor.background": "#0f172a"
            }
          });
          monaco.editor.setTheme("mcm-yaml");
          editor.updateOptions({
            minimap: { enabled: false },
            fontSize: 13,
            wordWrap: "on",
            scrollBeyondLastLine: false,
            readOnly: disabled
          });
        }}
        options={{
          minimap: { enabled: false },
          fontSize: 13,
          wordWrap: "on",
          scrollBeyondLastLine: false,
          readOnly: disabled,
          tabSize: 2,
          automaticLayout: true
        }}
        loading="Loading editor..."
      />
    </Card>
  );
}
