import React, { useState, useEffect, useCallback } from 'react';
import { Table, Space, Tag, Button, Popconfirm, message } from 'antd';
import { EditOutlined, DeleteOutlined, SyncOutlined } from '@ant-design/icons';

const ActionButtons = ({ record, onEdit, onDelete, onSync }) => {
  return (
    <Space size="middle">
      {!!onSync &&
        <Button
          type="text"
          icon={<SyncOutlined />}
          onClick={(e) => {
            e.stopPropagation();
            onSync(record.ID)
          }}
          style={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}
        />
      }

      {!!onEdit &&
        <Button
          type="text"
          icon={<EditOutlined />}
          onClick={(e) => {
            e.stopPropagation();
            onEdit(record)
          }}
          style={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}
        />
      }

      {!!onDelete &&
        <div onClick={(e) => e.stopPropagation()}>
          <Popconfirm
            title="Delete dependency"
            description="Are you sure you want to remove this package?"
            onConfirm={(e) => { onDelete(record.ID) }}
            okText="Yes"
            cancelText="No"
            okButtonProps={{ danger: true }}
          >
            <Button
              type="text"
              danger
              icon={<DeleteOutlined />}
              style={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}
            />
          </Popconfirm>
        </div>
      }
    </Space>
  );
};

export default ActionButtons;
