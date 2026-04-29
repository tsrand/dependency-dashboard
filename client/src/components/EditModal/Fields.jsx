import React, { useEffect } from 'react';
import { Modal, Form, Input, Select, Space } from 'antd';

const { Option } = Select;

const SystemField = () => (
  <Form.Item
    name="System"
    label="System"
    rules={[{ required: true }]}
    style={{ width: 120 }}
  >
    <Select>
      <Option value="NPM">NPM</Option>
      <Option value="GO">GO</Option>
      <Option value="PYPI">PYPI</Option>
      <Option value="CARGO">CARGO</Option>
      <Option value="MAVEN">MAVEN</Option>
    </Select>
  </Form.Item>
);

const NameField = () => (
  <Form.Item
    name="Name"
    label="Package Name"
    rules={[{ required: true, message: 'Required' }]}
    style={{ width: 220 }}
  >
    <Input placeholder="e.g. react" />
  </Form.Item>
);

const VersionField = () => (
  <Form.Item
    name="Version"
    label="Version"
    rules={[{ required: true, message: 'Required' }]}
    style={{ width: 150 }}
  >
    <Input placeholder="e.g. 18.2.0" />
  </Form.Item>
);


export { SystemField, NameField, VersionField }
