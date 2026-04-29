import React, { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { Table, Button, Input, InputNumber, Space, Card, Typography, Tag, message } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import { Search, ShieldCheck } from 'lucide-react';

import { useProjects, useFilters } from '../hooks';

import { ProjectTable } from '../components/Table';
import EditModal from '../components/EditModal';
import Chart from '../components/Chart';
import Header from '../components/Header'
import { NameFilter, ScoreFilter } from '../components/Filter'

const { Title } = Typography;

const Projects = () => {
  const navigate = useNavigate();
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingRecord, setEditingRecord] = useState(null);
  const { filters, updateFilter, setPage } = useFilters();
  const { data, loading, methods } = useProjects(filters);

  const showAddModal = () => {
    setEditingRecord(null);
    setIsModalOpen(true);
  };

  const showEditModal = (record) => {
    setEditingRecord(record);
    setIsModalOpen(true);
  };

  const handleRowClick = (record) => navigate(`/project/${record.ID}/dependencies`);

  return (
    <div style={{ padding: '40px', background: '#f5f5f5', minHeight: '100vh' }}>
      <Card>
        <Space orientation="vertical" size="large" style={{ width: '100%' }}>
          <Header text="Dependency Dashboard" />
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
          <ProjectTable
            data={data}
            loading={loading}
            currentSort={filters.sort}
            page={filters.page}
            pageSize={filters.pageSize}
            onSort={(val) => updateFilter('sort', val)}
            onRowClick={handleRowClick}
            onSync={methods.handleSync}
            onEdit={showEditModal}
            onDelete={methods.handleDelete}
            onPageChange={(val) => updateFilter('page', val)}
            onPageSizeChange={(val) => updateFilter('pageSize', val)}
          />
        </Space>
        <Button
          type="primary"
          icon={<PlusOutlined />}
          onClick={showAddModal}
        >
          Add Dependency
        </Button>
      </Card>

      <Chart data={data.Data} />

      <EditModal
        loading={loading}
        visible={isModalOpen}
        onSave={methods.handleSave}
        initialData={editingRecord}
        onCancel={() => setIsModalOpen(false)}
      />
    </div>
  );
};

export default Projects;
