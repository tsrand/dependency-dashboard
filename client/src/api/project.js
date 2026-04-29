import axios from 'axios';

const apiClient = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

export const projectService = {
  getAll: async (queryParams) => {
    try {
      const size = queryParams.pageSize
      const from = (queryParams.page - 1) * size

      const response = await apiClient.get('/projects', {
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
      console.error('Error fetching projects:', error);
      throw error;
    }
  },

  get: async (id) => {
    try {
      const response = await apiClient.get(`/projects/${id}`);
      return response.data;
    } catch (error) {
      console.error('Error fetching project:', error);
      throw error;
    }
  },

  create: async (payload) => {
    try {
      const response = await apiClient.post('/projects', payload);
      return response.data;
    } catch (error) {
      console.error(`Error creating project ${name}:`, error);
      throw error;
    }
  },

  update: async (id, payload) => {
    try {
      const response = await apiClient.put(`/projects/${id}`, payload);
      return response.data;
    } catch (error) {
      console.error(`Error updating project ${id}:`, error);
      throw error;
    }
  },

  delete: async (id) => {
    try {
      await apiClient.delete(`/projects/${id}`);
      return true;
    } catch (error) {
      console.error(`Error deleting project ${id}:`, error);
      throw error;
    }
  },

  sync: async (id) => {
    try {
      await apiClient.post(`/projects/${id}/sync`);
      return true;
    } catch (error) {
      console.error(`Error deleting project ${id}:`, error);
      throw error;
    }
  },

  searchExternal: async (name) => {
    try {
      const response = await apiClient.get('/projects/external', { params: { name } });
      return response.data;
    } catch (error) {
      console.error('Error fetching projects:', error);
      throw error;
    }
  },

  getDependencies: async (id, queryParams) => {
    try {
      const response = await apiClient.get(`/projects/${id}/dependencies`, { params: queryParams });
      return response.data;
    } catch (error) {
      console.error('Error fetching projects:', error);
      throw error;
    }
  },
};
