import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Table, Button, Input, InputNumber, Space, Card, Typography, Tag, message } from 'antd';
import { PlusOutlined, ArrowLeftOutlined } from '@ant-design/icons';
import { Search, ShieldCheck } from 'lucide-react';

import { useFilters, useDependencies, useProject } from '../hooks';
import { DependencyTable } from '../components/Table';
import Chart from '../components/Chart';
import ProjectInfo from '../components/ProjectInfo';
import Header from '../components/Header'
import { NameFilter, ScoreFilter } from '../components/Filter'

const { Title } = Typography;

const Dependencies = () => {
  const { id } = useParams();
  const navigate = useNavigate();

  const { filters, updateFilter, setPage } = useFilters();
  const { data, loading, methods } = useDependencies(id, filters);
  const { data: project } = useProject(id);

  return (
    <div style={{ padding: '40px', background: '#f5f5f5', minHeight: '100vh' }}>
      <Card>
        <Space orientation="vertical" size="large" style={{ width: '100%' }}>
          <Button
            icon={<ArrowLeftOutlined />}
            onClick={() => navigate(-1)}
            style={{ marginBottom: '20px' }}
          >
            Back to Projects
          </Button>

          <ProjectInfo project={project} />

          <Space size="middle" style={{ marginBottom: '20px' }}>
            <NameFilter
              value={filters.name}
              onChange={(val) => updateFilter('name', val)}
            />
            <ScoreFilter
              value={filters.minScore}
              onChange={(val) => updateFilter('minScore', val)}
            />
          </Space>

          <DependencyTable
            data={data}
            loading={loading}
            currentSort={filters.sort}
            page={filters.page}
            pageSize={filters.pageSize}
            onSort={(val) => updateFilter('sort', val)}
            onDelete={methods.handleDelete}
            onPageChange={(val) => updateFilter('page', val)}
            onPageSizeChange={(val) => updateFilter('pageSize', val)}
          />
        </Space>
      </Card>

      <Chart data={data.Data} />
    </div>
  );
};

export default Dependencies;
