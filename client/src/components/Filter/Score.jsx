import { InputNumber } from 'antd';

export const ScoreFilter = ({ value, onChange }) => (
  <InputNumber
    placeholder="Min OpenSSF Score"
    min={0}
    max={10}
    step={0.1}
    value={value}
    onChange={onChange}
    style={{ width: 200 }}
  />
);
