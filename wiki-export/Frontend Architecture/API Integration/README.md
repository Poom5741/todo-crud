# API Integration

## Introduction

This document details the API integration architecture for the frontend applications in the e-learning platform. It covers the service layer implementation, data fetching strategies, error handling, authentication integration, and real-time communication patterns.

## Service Layer Architecture

### Core API Client Configuration

```typescript
// services/api.ts
import axios, { AxiosInstance } from 'axios';

class ApiClient {
  private client: AxiosInstance;

  constructor(baseURL: string) {
    this.client = axios.create({
      baseURL,
      timeout: 30000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    this.setupInterceptors();
  }

  private setupInterceptors() {
    // Request interceptor for authentication
    this.client.interceptors.request.use(
      (config) => {
        const token = localStorage.getItem('access_token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );

    // Response interceptor for error handling
    this.client.interceptors.response.use(
      (response) => response,
      async (error) => {
        if (error.response?.status === 401) {
          await this.handleTokenRefresh();
        }
        return Promise.reject(error);
      }
    );
  }
}

export const apiClient = new ApiClient(process.env.NEXT_PUBLIC_API_URL);
```

## TanStack Query Integration

### Query Configuration and Hooks

```typescript
// hooks/useCourses.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { courseService } from '../services/courseService';

export const courseKeys = {
  all: ['courses'] as const,
  lists: () => [...courseKeys.all, 'list'] as const,
  list: (filters: Record<string, unknown>) =>
    [...courseKeys.lists(), { filters }] as const,
  details: () => [...courseKeys.all, 'detail'] as const,
  detail: (id: string) => [...courseKeys.details(), id] as const,
};

export const useCourses = (params?: {
  category?: string;
  difficulty?: string;
  page?: number;
  limit?: number;
}) => {
  return useQuery({
    queryKey: courseKeys.list(params || {}),
    queryFn: () => courseService.getCourses(params),
    select: (data) => data.data,
    staleTime: 5 * 60 * 1000, // 5 minutes
    cacheTime: 10 * 60 * 1000, // 10 minutes
    keepPreviousData: true,
  });
};
```

## Authentication Integration

### Token Management

```typescript
// utils/tokenManager.ts
class TokenManager {
  private refreshPromise: Promise<string> | null = null;

  async getValidToken(): Promise<string | null> {
    const token = localStorage.getItem('access_token');

    if (!token) return null;

    if (this.isTokenExpired(token)) {
      return await this.refreshToken();
    }

    return token;
  }

  private isTokenExpired(token: string): boolean {
    try {
      const payload = JSON.parse(atob(token.split('.')[1]));
      return payload.exp * 1000 < Date.now();
    } catch {
      return true;
    }
  }
}

export const tokenManager = new TokenManager();
```

## Error Handling and User Feedback

### Global Error Handling

```typescript
// hooks/useErrorHandler.ts
export const useErrorHandler = () => {
  return useCallback((error: any, context?: string) => {
    console.error(`Error ${context ? `in ${context}` : ''}:`, error);

    const message = error?.response?.data?.message ||
                   error?.message ||
                   'An unexpected error occurred';

    toast.error(message);
  }, []);
};
```

## Real-time Communication

### WebSocket Integration

```typescript
// services/websocketService.ts
class WebSocketService {
  private ws: WebSocket | null = null;
  private listeners: Map<string, Set<Function>> = new Map();

  connect() {
    const token = localStorage.getItem('access_token');
    const wsUrl = `${process.env.NEXT_PUBLIC_WS_URL}?token=${token}`;

    this.ws = new WebSocket(wsUrl);

    this.ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        this.notifyListeners(data.type, data.payload);
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };
  }

  subscribe(eventType: string, callback: Function) {
    if (!this.listeners.has(eventType)) {
      this.listeners.set(eventType, new Set());
    }
    this.listeners.get(eventType)!.add(callback);

    return () => {
      this.listeners.get(eventType)?.delete(callback);
    };
  }
}

export const websocketService = new WebSocketService();
```

## Performance Optimization

### Request Deduplication and Caching

```typescript
// utils/requestCache.ts
class RequestCache {
  private cache: Map<string, Promise<any>> = new Map();

  async getCachedRequest<T>(key: string, requestFn: () => Promise<T>): Promise<T> {
    if (this.cache.has(key)) {
      return this.cache.get(key);
    }

    const promise = requestFn();
    this.cache.set(key, promise);

    try {
      const result = await promise;
      setTimeout(() => this.cache.delete(key), 5000); // Cache for 5 seconds
      return result;
    } catch (error) {
      this.cache.delete(key);
      throw error;
    }
  }
}

export const requestCache = new RequestCache();
```

## Best Practices

### API Design Patterns

1. **Consistent Response Format**: All API responses follow a standard structure
2. **Error Handling**: Standardized error codes and messages
3. **Pagination**: Cursor-based pagination for large datasets
4. **Filtering and Sorting**: Query parameter conventions
5. **Versioning**: API version management strategy

### Performance Guidelines

1. **Query Optimization**: Use appropriate stale times and cache periods
2. **Data Transformation**: Transform data at the service layer
3. **Optimistic Updates**: Implement for better user experience
4. **Background Synchronization**: Keep data fresh without user awareness
5. **Error Recovery**: Graceful degradation and retry mechanisms

## Conclusion

The API integration architecture provides a robust, scalable, and maintainable foundation for frontend-backend communication. The combination of modern React patterns, TanStack Query for data management, and comprehensive error handling ensures a reliable user experience.
