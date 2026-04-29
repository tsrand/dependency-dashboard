import React from 'react';
import { Typography } from 'antd';
import { ShieldCheck } from 'lucide-react';

const { Title } = Typography;

const Header = ({ text }) => {
  return (
    <Title level={2} style={{ margin: 0, display: 'flex', alignItems: 'center', gap: '10px' }}>
      <ShieldCheck color="#1890ff" size={32} />
      {text}
    </Title>
  );
};

export default Header;
