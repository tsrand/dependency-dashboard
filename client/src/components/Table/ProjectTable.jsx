import React, { useState, useEffect, useCallback } from 'react';
import { Table, Space, Tag, Button, Popconfirm, message } from 'antd';
import { EditOutlined, DeleteOutlined, SyncOutlined } from '@ant-design/icons';

import ActionButtons from './ActionButtons'

const renderDateLine = (label, dateValue, isSecondary = false) => {
  if (!dateValue) return null;

  const d = typeof dateValue === 'number' ? new Date(dateValue * 1000) : new Date(dateValue);

  const getTimeAgo = (seconds) => {
    const diff = Math.floor(Date.now() / 1000 - seconds);
    if (diff < 60) return 'just now';
    if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
    return `${Math.floor(diff / 86400)}d ago`;
  };

  const formatted = d.toLocaleString('en-GB', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: '70px 1fr',
      gap: '8px',
      fontSize: isSecondary ? '12px' : '13px',
      opacity: isSecondary ? 0.7 : 1,
      lineHeight: '1.4'
    }}>
      <span style={{ color: '#8c8c8c' }}>{label}:</span>
      <span style={{ whiteSpace: 'nowrap' }}>
        <span style={{ fontWeight: isSecondary ? 400 : 500 }}>{formatted}</span>
        <span style={{ color: '#999', marginLeft: '8px', fontSize: '11px' }}>
          • {getTimeAgo(dateValue)}
        </span>
      </span>
    </div>
  );
};


export const ProjectTable = ({
  data,
  loading,
  currentSort,
  page,
  pageSize,
  onSort,
  onPageChange,
  onPageSizeChange,
  onDelete,
  onEdit,
  onSync,
  onRowClick
}) => {
  const columns = [
    {
      title: 'Name',
      dataIndex: 'Name',
      key: 'name',
      sorter: true,
      render: (text) => <b>{text}</b>,
    },
    {
      title: 'OpenSSF Score',
      dataIndex: 'Score',
      key: 'score',
      sorter: true,
      render: (score) => (
        <Tag color={score > 7 ? 'green' : score > 4 ? 'orange' : 'red'}>
          {score?.toFixed(1) || 'N/A'}
        </Tag>
      ),
    },
    {
      title: 'System',
      dataIndex: 'System',
      key: 'system',
    },
    {
      title: 'Version',
      dataIndex: 'Version',
      key: 'version',
    },
    {
      title: 'Dependencies',
      dataIndex: 'DependenciesCount',
      key: 'dependencies',
    },
    {
      title: 'Updated at',
      key: 'update_at',
      width: 320,
      render: (_, record) => {
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
            {renderDateLine('Updated', record.LastUpdatedAt)}
            {renderDateLine('Synced', record.LastSyncAt, true)}
          </div>
        );
      },
    },
    {
      title: 'Action',
      key: 'action',
      width: 80,
      render: (_, record) => (
        <ActionButtons
          record={record}
          onEdit={onEdit}
          onDelete={onDelete}
          onSync={onSync}
        />
      ),
    },
  ];

  const handleTableChange = (pagination, filters, sorter) => {
    if (pagination.pageSize !== pageSize) {
      onPageSizeChange(pagination.pageSize);
      return;
    }

    const newSort = sorter.field && sorter.order
      ? `${sorter.field}:${sorter.order === 'ascend' ? 'asc' : 'desc'}`
      : null;

    if (newSort !== currentSort) {
      onSort(newSort);
    }

    if (pagination.current !== page) {
      onPageChange(pagination.current);
    }
  };

  const handleOnRow = (record) => ({
    onClick: () => onRowClick(record),
    style: { cursor: 'pointer' }
  })

  return (
    <Table
      columns={columns}
      dataSource={data?.Data}
      rowKey="ID"
      onRow={handleOnRow}
      loading={loading}
      onChange={handleTableChange}
      pagination={{
        current: page,
        pageSize: pageSize,
        total: data?.Count,
        showSizeChanger: true,
        pageSizeOptions: ['5', '10', '20'],
      }}
    />
  );
};

