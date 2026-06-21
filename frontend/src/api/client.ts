import axios, { AxiosError } from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1';

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: { 'Content-Type': 'application/json' },
});

apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

apiClient.interceptors.response.use(
  (response) => {
    const { code, message, data } = response.data;
    if (code !== '0000') {
      return Promise.reject(new Error(message || 'Request failed'));
    }
    response.data = data;
    return response;
  },
  (error: AxiosError<{ code?: string; message?: string }>) => {
    const code = error.response?.data?.code;
    const message = error.response?.data?.message || error.message;

    if (code === '1003') {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      if (window.location.pathname !== '/login') {
        window.location.href = '/login';
      }
    }

    return Promise.reject(new Error(message));
  },
);
