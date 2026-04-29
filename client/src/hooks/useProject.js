import { useState, useCallback, useEffect } from 'react';
import { message } from 'antd';
import { projectService } from '../api/project';

export const useProject = (id) => {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const result = await projectService.get(id);
      setData(result || []);
    } catch (err) {
      message.error('Load projects error');
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => { loadData() }, [loadData]);

  return {
    data,
    loading,
  };
};
