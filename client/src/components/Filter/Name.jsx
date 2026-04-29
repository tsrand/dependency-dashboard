import { Input } from 'antd';
import { Search } from 'lucide-react';

export const NameFilter = ({ value, onChange }) => (
  <Input
    placeholder="Search by name"
    prefix={<Search size={16} />}
    value={value}
    onChange={(e) => onChange(e.target.value)}
    style={{ width: 250 }}
    allowClear
  />
);
