import { Button } from "antd";

type Props = {
  onLoaded: (content: string) => void;
};

export function YamlImportButton({ onLoaded }: Props) {
  return (
    <Button
      onClick={() => {
        const input = document.createElement("input");
        input.type = "file";
        input.accept = ".yaml,.yml,text/yaml,text/plain";
        input.onchange = async () => {
          const file = input.files?.[0];
          if (!file) {
            return;
          }
          const content = await file.text();
          onLoaded(content);
        };
        input.click();
      }}
    >
      Import YAML
    </Button>
  );
}
