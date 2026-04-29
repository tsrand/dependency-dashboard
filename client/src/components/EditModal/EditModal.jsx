import React, { useEffect } from 'react';
import { Modal, Form, Space } from 'antd';

import { SystemField, NameField, VersionField } from './Fields'

const DependencyModal = ({ loading, visible, initialData, onSave, onCancel }) => {
  const [form] = Form.useForm();
  const isEdit = !!initialData;

  useEffect(() => {
    if (visible) {
      form.resetFields();
    }

    if (initialData) {
      form.setFieldsValue(initialData);
    }
  }, [visible, initialData, form]);

  const handleOk = async () => {
    try {
      const values = await form.validateFields();
      await onSave(initialData?.ID, values);
    } catch (error) {
      console.error("Validation failed:", error);
    }
  };

  return (
    <Modal
      title={isEdit ? "Edit Dependency" : "Add New Dependency"}
      open={visible}
      onOk={handleOk}
      onCancel={onCancel}
      confirmLoading={loading}
      okText={isEdit ? "Save Changes" : "Add"}
      width={600}
      destroyOnHidden
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={{ System: 'NPM' }}
      >
        <Space align="start" style={{ width: '100%', justifyContent: 'space-between' }}>
          <SystemField />
          <NameField />
          <VersionField />
        </Space>

        <p style={{ color: '#8c8c8c', fontSize: '12px', marginTop: '16px' }}>
          * Make sure to provide exact name and version to fetch OpenSSF scores.
        </p>
      </Form>
    </Modal>
  );
};

export default DependencyModal;
