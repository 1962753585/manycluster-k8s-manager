import { Input } from "antd";

type ResourceSearchBarProps = {
  value: string;
  placeholder: string;
  onChange: (value: string) => void;
  width?: number;
};

export function ResourceSearchBar(props: ResourceSearchBarProps) {
  const { value, placeholder, onChange, width = 320 } = props;

  return (
    <Input.Search
      allowClear
      placeholder={placeholder}
      style={{ width }}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  );
}
