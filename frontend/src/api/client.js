import axios from 'axios';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add Bearer token to requests
apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Auth API
export const authAPI = {
  register: (data) => apiClient.post('/users/register', data),
  login: (data) => apiClient.post('/users/login', data),
  getProfile: () => apiClient.get('/users/me'),
  updateProfile: (data) => apiClient.put('/users/me', data),
  deleteAccount: () => apiClient.delete('/users/me'),
};

// Videos API
export const videosAPI = {
  list: (page = 1, limit = 20) => apiClient.get('/videos', { params: { page, limit } }),
  getById: (id) => apiClient.get(`/videos/${id}`),
  create: (data) => {
    const formData = new FormData();
    formData.append('title', data.title);
    formData.append('description', data.description);
    formData.append('video', data.video);
    return apiClient.post('/videos', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },
  delete: (id) => apiClient.delete(`/videos/${id}`),
};

// Photos API
export const photosAPI = {
  list: (page = 1, limit = 20) => apiClient.get('/photos', { params: { page, limit } }),
  getById: (id) => apiClient.get(`/photos/${id}`),
  create: (data) => {
    const formData = new FormData();
    formData.append('title', data.title);
    formData.append('description', data.description);
    formData.append('photo', data.photo);
    return apiClient.post('/photos', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },
  delete: (id) => apiClient.delete(`/photos/${id}`),
};

// Comments API
export const commentsAPI = {
  list: (page = 1, limit = 50) => apiClient.get('/comments', { params: { page, limit } }),
  create: (data) => apiClient.post('/comments', data),
};

// Likes API
export const likesAPI = {
  create: (data) => apiClient.post('/likes', data),
  delete: (data) => apiClient.delete('/likes', { data }),
};

// Media API
export const mediaAPI = {
  listAll: (page = 1, limit = 20) => apiClient.get('/media', { params: { page, limit } }),
};

export default apiClient;
