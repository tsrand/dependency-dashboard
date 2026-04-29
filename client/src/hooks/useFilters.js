import { useState, useCallback } from 'react';

export const useFilters = (initialValues = {}) => {
  const [filters, setFilters] = useState({
    name: '',
    minScore: null,
    page: 1,
    pageSize: 10,
    sort: null,
    ...initialValues
  });

  const updateFilter = useCallback((key, value) => {
    setFilters((prev) => ({
      ...prev,
      [key]: value,
      page: key === 'page' ? value : 1
    }));
  }, []);

  const setPage = useCallback((page) => {
    setFilters((prev) => ({ ...prev, page }));
  }, []);

  return { filters, updateFilter, setPage };
};
