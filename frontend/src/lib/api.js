import axios from 'axios';

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8081';

const api = axios.create({
  baseURL: API_URL,
  timeout: 30000, // 30 seconds timeout (bcrypt can take 1-3 seconds)
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests if available
api.interceptors.request.use(
  (config) => {
    if (typeof window !== 'undefined') {
      const token = localStorage.getItem('token');
      if (token) {
        config.headers.Authorization = `Bearer ${token}`;
      }
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Add response interceptor for better error handling
api.interceptors.response.use(
  (response) => response,
  (error) => {
    // Don't retry on error, just reject immediately
    return Promise.reject(error);
  }
);

export const authAPI = {
  register: async (username, password) => {
    const response = await api.post('/register', { username, password });
    return response.data;
  },
  login: async (username, password) => {
    const response = await api.post('/login', { username, password });
    return response.data;
  },
};

export const notesAPI = {
  getAll: async () => {
    const response = await api.get('/notes');
    return response.data;
  },
  getById: async (id) => {
    const response = await api.get(`/notes/${id}`);
    return response.data;
  },
  create: async (title, content, image_url) => {
    const response = await api.post('/notes', { title, content, image_url });
    return response.data;
  },
  delete: async (id) => {
    const response = await api.delete(`/notes/${id}`);
    return response.data;
  },
};

export default api;
