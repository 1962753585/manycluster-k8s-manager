import { Input, Space, Typography } from "antd";

type ResourceSearchBarProps = {
  value: string;
  placeholder: string;
  onChange: (value: string) => void;
  width?: number;
  resultCount?: number;
  scopeLabel?: string;
  disabled?: boolean;
};

export function ResourceSearchBar(props: ResourceSearchBarProps) {
  const {
    value,
    placeholder,
    onChange,
    width = 320,
    resultCount,
    scopeLabel,
    disabled
  } = props;

  return (
    <Space direction="vertical" size={4} align="end">
      <Input.Search
        allowClear
        disabled={disabled}
        placeholder={placeholder}
        style={{ width }}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
      {typeof resultCount === "number" ? (
        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
          {scopeLabel ? `${scopeLabel}：` : ""}
          共 {resultCount} 条结果
        </Typography.Text>
      ) : null}
    </Space>
  );
}
