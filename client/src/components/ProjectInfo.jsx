import React from 'react';
import { Card, Typography, Space, Descriptions, Tag } from 'antd';
import { GlobalOutlined, CalendarOutlined } from '@ant-design/icons';

const { Title, Text } = Typography;

const getTimeAgo = (seconds) => {
  const diff = Math.floor(Date.now() / 1000 - seconds);
  if (diff < 60) return 'just now';
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
  return `${Math.floor(diff / 86400)}d ago`;
};

const formatDate = (dateValue) => {
  if (!dateValue) return 'Never';

  const d = typeof dateValue === 'number' ? new Date(dateValue * 1000) : new Date(dateValue);

  return d.toLocaleString('en-GB', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
};

const ProjectInfo = ({ project, loading }) => {
  if (!project && !loading) return null;

  return (
    <Card
      bordered={false}
      loading={loading}
      style={{
        background: '#f5f5f5',
        borderRadius: '12px',
        marginBottom: '24px',
        boxShadow: '0 2px 8px rgba(0,0,0,0.05)',
        width: '40%'
      }}
    >
      <Space orientation="vertical" size="middle" style={{ width: '100%' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Title level={2} style={{ margin: 0, display: 'flex', alignItems: 'flex-end', gap: '8px' }}>
            <GlobalOutlined style={{ color: '#1890ff' }} />
            {project?.Name || 'Unknown Project'}
            <Text display="flex">{project?.Version || '0.0.0'}</Text>
          </Title>
          <Tag color="blue" style={{ fontSize: '14px', padding: '4px 12px', borderRadius: '6px' }}>
            {project?.System || 'N/A'}
          </Tag>
        </div>

        <Descriptions
          column={1}
          size="small"
          labelStyle={{
            width: '120px',
            color: '#8c8c8c',
            fontWeight: 400
          }}
        >
          <Descriptions.Item label="Score">
            <Text strong>{project?.Score?.toFixed(1) || 'N/A'}</Text>
          </Descriptions.Item>
          <Descriptions.Item label="Last Updated">
            <Space>
              <CalendarOutlined />
              {formatDate(project?.LastUpdatedAt)}
            </Space>
          </Descriptions.Item>
          <Descriptions.Item label="Last Sync">
            <Space>
              <CalendarOutlined />
              {formatDate(project?.LastSyncAt)}
            </Space>
          </Descriptions.Item>
          <Descriptions.Item label="Dependencies">
            <Text>{project?.DependenciesCount || '0'}</Text>
          </Descriptions.Item>
        </Descriptions>
      </Space>
    </Card>
  );
};

export default ProjectInfo;
