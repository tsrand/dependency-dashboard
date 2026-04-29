import { useState, useCallback, useEffect } from 'react';
import { message } from 'antd';
import { dependencyService } from '../api/dependency';

export const useDependencies = (id, filters) => {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const result = await dependencyService.getAll(id, filters);
      setData(result || []);
    } catch (err) {
      message.error('Load dependencies error');
    } finally {
      setLoading(false);
    }
  }, [filters, id]);


  const handleDelete = async (id) => {
    try {
      await dependencyService.delete(id);
      message.success('Dependency deleted!');
      loadData();
    } catch (err) {
      message.error(err.response?.data?.error || 'Delete failed');
    }
  };

  const handleSync = async (projectID) => {
    try {
      await dependencyService.syncAll(projectID);
      message.success('Sync successful!');
      loadData();
    } catch (err) {
      message.error(err.response?.data?.error || 'Sync failed');
    }
  };

  useEffect(() => { loadData(); }, [loadData]);

  return {
    data,
    loading,
    methods: {
      loadData,
      handleDelete,
      handleSync
    }
  };
};
