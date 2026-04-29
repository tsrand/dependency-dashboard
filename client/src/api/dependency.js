import axios from 'axios';

const apiClient = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

export const dependencyService = {
  getAll: async (projectID, queryParams) => {
    try {
      const size = queryParams.pageSize
      const from = (queryParams.page - 1) * size
      const response = await apiClient.get(`/projects/${projectID}/dependencies`, {
        params: {
          name: queryParams.name,
          minScore: queryParams.minScore,
          sort: queryParams.sort,
          from,
          size,
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching dependencies:', error);
      throw error;
    }
  },

  delete: async (id) => {
    try {
      await apiClient.delete(`/dependency/${id}`);
      return true;
    } catch (error) {
      console.error(`Error deleting dependency ${id}:`, error);
      throw error;
    }
  },

  syncAll: async (projectID) => {
    try {
      await apiClient.post(`/projects/${id}/sync`);
      return true;
    } catch (error) {
      console.error(`Error deleting dependency ${id}:`, error);
      throw error;
    }
  },
};
