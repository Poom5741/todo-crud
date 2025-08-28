# State Management

## Overview

The Sphere E-learning platform implements a comprehensive state management strategy using React Context API, TanStack Query for server state, and local component state. This approach provides optimal performance, maintainability, and developer experience.

## State Management Architecture

```mermaid
graph TB
    subgraph "Application State"
        AUTH[Authentication Context]
        USER[User Context]
        THEME[Theme Context]
        NOTIFICATION[Notification Context]
    end

    subgraph "Server State"
        QUERY[TanStack Query]
        CACHE[Query Cache]
        MUTATIONS[Mutations]
    end

    subgraph "Local State"
        COMPONENT[Component State]
        FORM[Form State]
        UI[UI State]
    end

    AUTH --> QUERY
    USER --> CACHE
    COMPONENT --> MUTATIONS
    FORM --> UI
```

## Context Providers

### Authentication Context

```typescript
// contexts/AuthContext.tsx
interface AuthContextType {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  login: (credentials: LoginCredentials) => Promise<void>;
  logout: () => void;
  refreshToken: () => Promise<void>;
}

export const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  const login = useCallback(async (credentials: LoginCredentials) => {
    setIsLoading(true);
    try {
      const response = await authService.login(credentials);
      setUser(response.user);
      tokenManager.setTokens(response.accessToken, response.refreshToken);
    } catch (error) {
      throw error;
    } finally {
      setIsLoading(false);
    }
  }, []);

  const logout = useCallback(() => {
    setUser(null);
    tokenManager.clearTokens();
    queryClient.clear();
  }, []);

  const refreshToken = useCallback(async () => {
    try {
      const response = await authService.refreshToken();
      tokenManager.setTokens(response.accessToken, response.refreshToken);
    } catch (error) {
      logout();
      throw error;
    }
  }, [logout]);

  const value = useMemo(() => ({
    user,
    isAuthenticated: !!user,
    isLoading,
    login,
    logout,
    refreshToken,
  }), [user, isLoading, login, logout, refreshToken]);

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
};
```

### Learning Context

```typescript
// contexts/LearningContext.tsx
interface LearningContextType {
  currentCourse: Course | null;
  currentLesson: Lesson | null;
  progress: CourseProgress | null;
  isPlaying: boolean;
  playbackSpeed: number;
  setCurrentCourse: (course: Course) => void;
  setCurrentLesson: (lesson: Lesson) => void;
  updateProgress: (progress: Partial<LessonProgress>) => void;
  togglePlayback: () => void;
  setPlaybackSpeed: (speed: number) => void;
}

export const LearningProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [currentCourse, setCurrentCourse] = useState<Course | null>(null);
  const [currentLesson, setCurrentLesson] = useState<Lesson | null>(null);
  const [progress, setProgress] = useState<CourseProgress | null>(null);
  const [isPlaying, setIsPlaying] = useState(false);
  const [playbackSpeed, setPlaybackSpeed] = useState(1);

  const updateProgressMutation = useMutation({
    mutationFn: (progressUpdate: Partial<LessonProgress>) =>
      progressService.updateLessonProgress(currentLesson?.id!, progressUpdate),
    onSuccess: (updatedProgress) => {
      setProgress(prev => ({
        ...prev!,
        lessonProgress: {
          ...prev!.lessonProgress,
          [currentLesson!.id]: updatedProgress,
        },
      }));
    },
  });

  const updateProgress = useCallback((progressUpdate: Partial<LessonProgress>) => {
    if (!currentLesson) return;
    updateProgressMutation.mutate(progressUpdate);
  }, [currentLesson, updateProgressMutation]);

  const togglePlayback = useCallback(() => {
    setIsPlaying(prev => !prev);
  }, []);

  return (
    <LearningContext.Provider value={{
      currentCourse,
      currentLesson,
      progress,
      isPlaying,
      playbackSpeed,
      setCurrentCourse,
      setCurrentLesson,
      updateProgress,
      togglePlayback,
      setPlaybackSpeed,
    }}>
      {children}
    </LearningContext.Provider>
  );
};
```

## Server State Management with TanStack Query

### Query Configuration

```typescript
// lib/queryClient.ts
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000, // 5 minutes
      cacheTime: 10 * 60 * 1000, // 10 minutes
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status === 404) {
          return false; // Don't retry 404s
        }
        return failureCount < 3;
      },
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 1,
    },
  },
});
```

### Query Keys Factory

```typescript
// lib/queryKeys.ts
export const queryKeys = {
  all: ['sphere'] as const,

  // Users
  users: () => [...queryKeys.all, 'users'] as const,
  user: (id: string) => [...queryKeys.users(), id] as const,
  userProfile: () => [...queryKeys.users(), 'profile'] as const,

  // Courses
  courses: () => [...queryKeys.all, 'courses'] as const,
  coursesList: (filters?: CourseFilters) =>
    [...queryKeys.courses(), 'list', filters] as const,
  course: (id: string) => [...queryKeys.courses(), id] as const,
  courseProgress: (courseId: string) =>
    [...queryKeys.course(courseId), 'progress'] as const,

  // Enrollments
  enrollments: () => [...queryKeys.all, 'enrollments'] as const,
  userEnrollments: (userId: string) =>
    [...queryKeys.enrollments(), 'user', userId] as const,
};
```

### Custom Query Hooks

```typescript
// hooks/queries/useCourses.ts
export const useCourses = (filters?: CourseFilters) => {
  return useQuery({
    queryKey: queryKeys.coursesList(filters),
    queryFn: () => courseService.getCourses(filters),
    select: (data) => data.courses,
    keepPreviousData: true,
  });
};

export const useCourse = (courseId: string) => {
  return useQuery({
    queryKey: queryKeys.course(courseId),
    queryFn: () => courseService.getCourse(courseId),
    enabled: !!courseId,
  });
};

export const useCourseProgress = (courseId: string) => {
  const { user } = useAuth();

  return useQuery({
    queryKey: queryKeys.courseProgress(courseId),
    queryFn: () => progressService.getCourseProgress(courseId),
    enabled: !!courseId && !!user,
    staleTime: 30 * 1000, // 30 seconds for real-time progress
  });
};
```

### Mutation Hooks

```typescript
// hooks/mutations/useCourseMutations.ts
export const useEnrollMutation = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (courseId: string) => enrollmentService.enroll(courseId),
    onSuccess: (enrollment, courseId) => {
      // Update course data to reflect enrollment
      queryClient.setQueryData(
        queryKeys.course(courseId),
        (oldData: Course) => ({
          ...oldData,
          isEnrolled: true,
          enrollmentId: enrollment.id,
        })
      );

      // Invalidate related queries
      queryClient.invalidateQueries(queryKeys.userEnrollments(enrollment.userId));

      // Show success notification
      toast.success('Successfully enrolled in course!');
    },
    onError: (error: ApiError) => {
      toast.error(error.message || 'Failed to enroll in course');
    },
  });
};

export const useUpdateProgressMutation = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ lessonId, progress }: {
      lessonId: string;
      progress: Partial<LessonProgress>;
    }) => progressService.updateLessonProgress(lessonId, progress),
    onMutate: async ({ lessonId, progress }) => {
      // Optimistic update
      const courseId = progress.courseId!;
      const queryKey = queryKeys.courseProgress(courseId);

      await queryClient.cancelQueries(queryKey);
      const previousProgress = queryClient.getQueryData(queryKey);

      queryClient.setQueryData(queryKey, (old: CourseProgress) => ({
        ...old,
        lessonProgress: {
          ...old.lessonProgress,
          [lessonId]: {
            ...old.lessonProgress[lessonId],
            ...progress,
          },
        },
      }));

      return { previousProgress };
    },
    onError: (error, variables, context) => {
      // Revert optimistic update
      if (context?.previousProgress) {
        queryClient.setQueryData(
          queryKeys.courseProgress(variables.progress.courseId!),
          context.previousProgress
        );
      }
      toast.error('Failed to update progress');
    },
    onSettled: (data, error, variables) => {
      queryClient.invalidateQueries(
        queryKeys.courseProgress(variables.progress.courseId!)
      );
    },
  });
};
```

## Local State Management

### Form State Management

```typescript
// hooks/useFormState.ts
interface UseFormStateOptions<T> {
  initialValues: T;
  validate?: (values: T) => Record<string, string>;
  onSubmit: (values: T) => Promise<void> | void;
}

export const useFormState = <T extends Record<string, any>>({
  initialValues,
  validate,
  onSubmit,
}: UseFormStateOptions<T>) => {
  const [values, setValues] = useState<T>(initialValues);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [touched, setTouched] = useState<Record<string, boolean>>({});

  const setValue = useCallback((name: keyof T, value: any) => {
    setValues(prev => ({ ...prev, [name]: value }));

    // Clear error when value changes
    if (errors[name as string]) {
      setErrors(prev => ({ ...prev, [name]: undefined }));
    }
  }, [errors]);

  const setFieldTouched = useCallback((name: keyof T, isTouched = true) => {
    setTouched(prev => ({ ...prev, [name]: isTouched }));
  }, []);

  const validateForm = useCallback(() => {
    if (!validate) return true;

    const validationErrors = validate(values);
    setErrors(validationErrors);

    return Object.keys(validationErrors).length === 0;
  }, [validate, values]);

  const handleSubmit = useCallback(async (e?: React.FormEvent) => {
    e?.preventDefault();

    if (!validateForm()) return;

    setIsSubmitting(true);
    try {
      await onSubmit(values);
    } catch (error) {
      console.error('Form submission error:', error);
    } finally {
      setIsSubmitting(false);
    }
  }, [validateForm, onSubmit, values]);

  const reset = useCallback(() => {
    setValues(initialValues);
    setErrors({});
    setTouched({});
    setIsSubmitting(false);
  }, [initialValues]);

  return {
    values,
    errors,
    touched,
    isSubmitting,
    setValue,
    setFieldTouched,
    handleSubmit,
    reset,
    isValid: Object.keys(errors).length === 0,
  };
};
```

### UI State Management

```typescript
// hooks/useUIState.ts
export const useUIState = () => {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [notifications, setNotifications] = useState<Notification[]>([]);

  const addNotification = useCallback((notification: Omit<Notification, 'id'>) => {
    const id = Date.now().toString();
    const newNotification = { ...notification, id };

    setNotifications(prev => [...prev, newNotification]);

    // Auto-remove after 5 seconds
    setTimeout(() => {
      removeNotification(id);
    }, 5000);

    return id;
  }, []);

  const removeNotification = useCallback((id: string) => {
    setNotifications(prev => prev.filter(n => n.id !== id));
  }, []);

  const toggleSidebar = useCallback(() => {
    setSidebarOpen(prev => !prev);
  }, []);

  return {
    sidebarOpen,
    modalOpen,
    loading,
    notifications,
    setSidebarOpen,
    setModalOpen,
    setLoading,
    addNotification,
    removeNotification,
    toggleSidebar,
  };
};
```

## State Persistence

### Local Storage Integration

```typescript
// utils/storage.ts
class StorageManager {
  private prefix = 'sphere_';

  setItem<T>(key: string, value: T): void {
    try {
      const serializedValue = JSON.stringify(value);
      localStorage.setItem(this.prefix + key, serializedValue);
    } catch (error) {
      console.warn('Failed to save to localStorage:', error);
    }
  }

  getItem<T>(key: string, defaultValue?: T): T | undefined {
    try {
      const item = localStorage.getItem(this.prefix + key);
      return item ? JSON.parse(item) : defaultValue;
    } catch (error) {
      console.warn('Failed to read from localStorage:', error);
      return defaultValue;
    }
  }

  removeItem(key: string): void {
    localStorage.removeItem(this.prefix + key);
  }

  clear(): void {
    Object.keys(localStorage)
      .filter(key => key.startsWith(this.prefix))
      .forEach(key => localStorage.removeItem(key));
  }
}

export const storage = new StorageManager();
```

### Persistent State Hook

```typescript
// hooks/usePersistentState.ts
export const usePersistentState = <T>(
  key: string,
  defaultValue: T
): [T, React.Dispatch<React.SetStateAction<T>>] => {
  const [state, setState] = useState<T>(() => {
    return storage.getItem(key, defaultValue);
  });

  useEffect(() => {
    storage.setItem(key, state);
  }, [key, state]);

  return [state, setState];
};

// Usage example
export const useTheme = () => {
  const [theme, setTheme] = usePersistentState<'light' | 'dark'>('theme', 'light');

  const toggleTheme = useCallback(() => {
    setTheme(prev => prev === 'light' ? 'dark' : 'light');
  }, [setTheme]);

  return { theme, setTheme, toggleTheme };
};
```

## State DevTools Integration

### Redux DevTools for Context

```typescript
// utils/devtools.ts
export const useContextWithDevTools = <T>(
  context: React.Context<T>,
  name: string
) => {
  const contextValue = useContext(context);

  useEffect(() => {
    if (typeof window !== 'undefined' && window.__REDUX_DEVTOOLS_EXTENSION__) {
      const devtools = window.__REDUX_DEVTOOLS_EXTENSION__.connect({
        name: `Sphere ${name} Context`,
      });

      devtools.init(contextValue);

      return () => devtools.disconnect();
    }
  }, [contextValue, name]);

  return contextValue;
};
```

## Best Practices

### State Management Guidelines

1. **Server State**: Use TanStack Query for all server-related data
2. **Global Client State**: Use React Context for authentication, theme, etc.
3. **Local Component State**: Use useState for component-specific UI state
4. **Form State**: Use custom hooks or libraries like React Hook Form
5. **Derived State**: Compute derived state instead of storing it

### Performance Optimizations

1. **Memo Optimization**: Wrap context values in useMemo
2. **Selective Subscriptions**: Split contexts by concern
3. **Query Invalidation**: Be strategic about cache invalidation
4. **Optimistic Updates**: Implement for better UX
5. **Background Refetching**: Keep data fresh without user awareness

### Error Handling

1. **Error Boundaries**: Wrap context providers with error boundaries
2. **Query Error Handling**: Centralize error handling in query client
3. **Mutation Error Feedback**: Provide clear user feedback on failures
4. **Fallback States**: Always provide loading and error states

---

This state management architecture ensures predictable state flow, optimal performance, and excellent developer experience across the Sphere E-learning platform.
