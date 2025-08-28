import axios, { AxiosInstance, AxiosResponse } from 'axios';
import Cookies from 'js-cookie';
import {
  User,
  Todo,
  LoginRequest,
  RegisterRequest,
  UpdateProfileRequest,
  ChangePasswordRequest,
  CreateTodoRequest,
  UpdateTodoRequest,
  TodoFilters,
  TodoListResponse,
  AuthResponse,
  ApiResponse,
  ApiError,
} from '@/types/api';

class ApiClient {
  private client: AxiosInstance;
  private baseURL: string;
  private tokenKey: string;

  constructor() {
    // Prefer env; otherwise, in browser use same-origin with relative paths
    const envURL = process.env.NEXT_PUBLIC_API_URL;
    const isBrowser = typeof window !== 'undefined';
    this.baseURL = envURL && envURL.trim() !== '' ? envURL : (isBrowser ? '' : 'http://localhost:3000');
    this.tokenKey = process.env.NEXT_PUBLIC_TOKEN_STORAGE_KEY || 'auth_token';
    
    this.client = axios.create({
      baseURL: this.baseURL,
      timeout: 10000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Request interceptor to add auth token
    this.client.interceptors.request.use(
      (config) => {
        const token = Cookies.get(this.tokenKey);
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => {
        return Promise.reject(error);
      }
    );

    // Response interceptor for error handling
    this.client.interceptors.response.use(
      (response: AxiosResponse) => {
        return response;
      },
      (error) => {
        const apiError: ApiError = {
          message: error.response?.data?.error || error.message || 'An error occurred',
          status: error.response?.status || 500,
          code: error.response?.data?.code,
        };

        // Handle 401 errors by clearing auth token
        if (error.response?.status === 401) {
          this.clearAuth();
          // Redirect to login if not already there
          if (typeof window !== 'undefined' && !window.location.pathname.includes('/login')) {
            window.location.href = '/login';
          }
        }

        return Promise.reject(apiError);
      }
    );
  }

  // Auth methods
  setAuthToken(token: string): void {
    Cookies.set(this.tokenKey, token, {
      expires: 7,
      secure: process.env.NODE_ENV === 'production',
      sameSite: 'strict',
    });
  }

  clearAuth(): void {
    Cookies.remove(this.tokenKey);
  }

  getAuthToken(): string | undefined {
    return Cookies.get(this.tokenKey);
  }

  isAuthenticated(): boolean {
    return !!this.getAuthToken();
  }

  // Authentication API
  async login(credentials: LoginRequest): Promise<AuthResponse> {
    const response = await this.client.post<ApiResponse<AuthResponse>>('/api/v1/login', credentials);
    const authData = response.data.data!;
    this.setAuthToken(authData.token);
    return authData;
  }

  async register(userData: RegisterRequest): Promise<AuthResponse> {
    const response = await this.client.post<ApiResponse<AuthResponse>>('/api/v1/register', userData);
    const authData = response.data.data!;
    this.setAuthToken(authData.token);
    return authData;
  }

  async logout(): Promise<void> {
    this.clearAuth();
  }

  // User API
  async getProfile(): Promise<User> {
    const response = await this.client.get<ApiResponse<User>>('/api/v1/user/profile');
    return response.data.data!;
  }

  async updateProfile(data: UpdateProfileRequest): Promise<User> {
    const response = await this.client.put<ApiResponse<User>>('/api/v1/user/profile', data);
    return response.data.data!;
  }

  async changePassword(data: ChangePasswordRequest): Promise<void> {
    await this.client.put('/api/v1/user/password', data);
  }

  async deactivateAccount(): Promise<void> {
    await this.client.delete('/api/v1/user/account');
    this.clearAuth();
  }

  // Todo API
  async getTodos(filters?: TodoFilters): Promise<TodoListResponse> {
    const params = new URLSearchParams();
    
    if (filters) {
      if (filters.page) params.append('page', filters.page.toString());
      if (filters.limit) params.append('limit', filters.limit.toString());
      if (filters.status) params.append('status', filters.status);
      if (filters.priority) params.append('priority', filters.priority);
      if (filters.search) params.append('search', filters.search);
    }

    const response = await this.client.get<ApiResponse<TodoListResponse>>(
      `/api/v1/todos?${params.toString()}`
    );
    return response.data.data!;
  }

  async getTodo(id: string): Promise<Todo> {
    const response = await this.client.get<ApiResponse<Todo>>(`/api/v1/todos/${id}`);
    return response.data.data!;
  }

  async createTodo(data: CreateTodoRequest): Promise<Todo> {
    const response = await this.client.post<ApiResponse<Todo>>('/api/v1/todos', data);
    return response.data.data!;
  }

  async updateTodo(id: string, data: UpdateTodoRequest): Promise<Todo> {
    const response = await this.client.put<ApiResponse<Todo>>(`/api/v1/todos/${id}`, data);
    return response.data.data!;
  }

  async deleteTodo(id: string): Promise<void> {
    await this.client.delete(`/api/v1/todos/${id}`);
  }

  async toggleTodo(id: string): Promise<Todo> {
    const response = await this.client.patch<ApiResponse<Todo>>(`/api/v1/todos/${id}/toggle`);
    return response.data.data!;
  }

  // Health check
  async healthCheck(): Promise<{ status: string }> {
    const response = await this.client.get<{ status: string }>(`/health`);
    return response.data;
  }
}

// Export singleton instance
export const apiClient = new ApiClient();
export default apiClient;
