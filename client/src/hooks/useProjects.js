import { useState, useCallback, useEffect } from 'react';
import { message } from 'antd';
import { projectService } from '../api/project';

export const useProjects = (filters) => {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const result = await projectService.getAll(filters);
      setData(result || []);
    } catch (err) {
      message.error('Load projects error');
    } finally {
      setLoading(false);
    }
  }, [filters]);


  const handleSave = async (id, values) => {
    setLoading(true);
    try {
      if (id) {
        await projectService.update(id, values);
        message.success('Updated successfully');
      } else {
        await projectService.create(values);
        message.success('Added successfully');
      }
      loadData();
    } catch (err) {
      message.error('Save failed');
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (id) => {
    setLoading(true);
    try {
      await projectService.delete(id);
      message.success('Project deleted!');
      loadData();
    } catch (err) {
      message.error(err.response?.data?.error || 'Delete failed');
    } finally {
      setLoading(false);
    }
  };

  const handleSync = async (id) => {
    setLoading(true);
    try {
      await projectService.sync(id);
      message.success('Sync successful!');
      loadData();
    } catch (err) {
      message.error(err.response?.data?.error || 'Sync failed');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { loadData() }, [loadData]);

  return {
    data,
    loading,
    methods: {
      loadData,
      handleSave,
      handleDelete,
      handleSync
    }
  };
};
