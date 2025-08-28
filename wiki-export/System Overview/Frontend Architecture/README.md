# Frontend Architecture Overview

## Introduction

The Sphere E-learning platform's frontend architecture is built with React and Next.js, implementing modern web development practices including server-side rendering, progressive web app capabilities, and responsive design. The frontend consists of two main applications: the learner-facing application and the administrative backoffice interface.

## Application Structure

```mermaid
graph TB
    subgraph "Frontend Applications"
        LEARNER[Learner App<br/>React/Next.js :3000]
        ADMIN[Admin App<br/>React/Next.js :3030]
    end

    subgraph "Shared Libraries"
        UI_LIB[UI Component Library]
        UTILS[Utility Functions]
        API_CLIENT[API Client SDK]
        STATE[State Management]
    end

    subgraph "External Services"
        API[Backend API :8080]
        BACKOFFICE_API[Backoffice API :8090]
        CDN[Content Delivery Network]
        ANALYTICS[Analytics Service]
    end

    LEARNER --> UI_LIB
    LEARNER --> API_CLIENT
    LEARNER --> STATE
    ADMIN --> UI_LIB
    ADMIN --> API_CLIENT

    API_CLIENT --> API
    API_CLIENT --> BACKOFFICE_API

    LEARNER --> CDN
    ADMIN --> CDN

    LEARNER --> ANALYTICS
    ADMIN --> ANALYTICS
```

## Technology Stack

### Core Technologies

- **React 18**: Component-based UI library with concurrent features
- **Next.js 13+**: Full-stack framework with App Router
- **TypeScript**: Type-safe JavaScript development
- **Tailwind CSS**: Utility-first CSS framework
- **TanStack Query**: Server state management and caching
- **Zustand**: Client state management
- **React Hook Form**: Form handling and validation

### Development Tools

- **ESLint**: Code linting and style enforcement
- **Prettier**: Code formatting
- **Husky**: Git hooks for quality gates
- **Jest**: Unit testing framework
- **Playwright**: End-to-end testing
- **Storybook**: Component documentation and testing

## Application Architecture

### Learner Application Structure

```
front/
├── src/
│   ├── app/                    # Next.js App Router
│   │   ├── (auth)/            # Authentication routes
│   │   ├── courses/           # Course browsing and learning
│   │   ├── dashboard/         # User dashboard
│   │   └── profile/           # User profile management
│   ├── components/            # Reusable UI components
│   │   ├── ui/               # Basic UI components
│   │   ├── forms/            # Form components
│   │   └── course/           # Course-specific components
│   ├── hooks/                # Custom React hooks
│   ├── lib/                  # Utility libraries
│   ├── providers/            # Context providers
│   ├── services/             # API services
│   ├── store/                # State management
│   └── types/                # TypeScript type definitions
```

### Component Architecture

```typescript
// Component hierarchy example
export const CoursePlayer: React.FC<CoursePlayerProps> = ({
  course,
  currentLesson,
  onLessonComplete,
}) => {
  const { updateProgress } = useProgress();
  const { trackEvent } = useAnalytics();

  return (
    <div className="course-player">
      <CourseHeader course={course} />

      <div className="course-content">
        <LessonSidebar lessons={course.lessons} currentLesson={currentLesson} />

        <LessonPlayer
          lesson={currentLesson}
          onProgress={updateProgress}
          onComplete={onLessonComplete}
        />
      </div>

      <CourseProgress
        progress={course.progress}
        totalLessons={course.lessons.length}
      />
    </div>
  );
};

// Reusable UI component
export const Button: React.FC<ButtonProps> = ({
  variant = "primary",
  size = "md",
  children,
  ...props
}) => {
  const baseStyles =
    "inline-flex items-center justify-center font-medium rounded-lg transition-colors";
  const variantStyles = {
    primary: "bg-blue-600 text-white hover:bg-blue-700",
    secondary: "bg-gray-200 text-gray-900 hover:bg-gray-300",
    outline: "border border-gray-300 bg-white hover:bg-gray-50",
  };
  const sizeStyles = {
    sm: "px-3 py-2 text-sm",
    md: "px-4 py-2 text-base",
    lg: "px-6 py-3 text-lg",
  };

  return (
    <button
      className={cn(baseStyles, variantStyles[variant], sizeStyles[size])}
      {...props}
    >
      {children}
    </button>
  );
};
```

## State Management Strategy

### Server State with TanStack Query

```typescript
// API client configuration
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000, // 5 minutes
      cacheTime: 10 * 60 * 1000, // 10 minutes
      retry: (failureCount, error) => {
        if (error instanceof Error && error.message.includes("401")) {
          return false; // Don't retry unauthorized requests
        }
        return failureCount < 3;
      },
    },
  },
});

// Query hooks
export const useCoursesQuery = (filters?: CourseFilters) => {
  return useQuery({
    queryKey: ["courses", filters],
    queryFn: () => coursesService.getCourses(filters),
    keepPreviousData: true,
  });
};

export const useCourseQuery = (courseId: string) => {
  return useQuery({
    queryKey: ["course", courseId],
    queryFn: () => coursesService.getCourse(courseId),
    enabled: !!courseId,
  });
};

// Mutation hooks
export const useEnrollMutation = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (courseId: string) => enrollmentService.enroll(courseId),
    onSuccess: (data, courseId) => {
      // Update course data
      queryClient.setQueryData(["course", courseId], (old: Course) => ({
        ...old,
        isEnrolled: true,
      }));

      // Invalidate user courses
      queryClient.invalidateQueries(["user-courses"]);
    },
  });
};
```

### Client State with Zustand

```typescript
// Auth store
interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  login: (credentials: LoginCredentials) => Promise<void>;
  logout: () => void;
}

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  isAuthenticated: false,

  login: async (credentials) => {
    try {
      const { user, token } = await authService.login(credentials);

      // Store token
      localStorage.setItem("auth_token", token);

      // Update state
      set({ user, isAuthenticated: true });
    } catch (error) {
      throw error;
    }
  },

  logout: () => {
    localStorage.removeItem("auth_token");
    set({ user: null, isAuthenticated: false });
  },
}));

// UI state store
interface UIState {
  theme: "light" | "dark";
  sidebarOpen: boolean;
  toggleSidebar: () => void;
  setTheme: (theme: "light" | "dark") => void;
}

export const useUIStore = create<UIState>((set) => ({
  theme: "light",
  sidebarOpen: false,

  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  setTheme: (theme) => set({ theme }),
}));
```

## Routing and Navigation

### Next.js App Router Configuration

```typescript
// app/layout.tsx - Root layout
export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body className={inter.className}>
        <Providers>
          <div className="min-h-screen bg-background">
            <Header />
            <main>{children}</main>
            <Footer />
          </div>
          <Toaster />
        </Providers>
      </body>
    </html>
  );
}

// app/(auth)/login/page.tsx - Login page
export default function LoginPage() {
  return (
    <div className="container mx-auto max-w-md py-12">
      <Card>
        <CardHeader>
          <CardTitle>Sign In</CardTitle>
        </CardHeader>
        <CardContent>
          <LoginForm />
        </CardContent>
      </Card>
    </div>
  );
}

// app/courses/[id]/page.tsx - Course detail page
export default async function CoursePage({
  params,
}: {
  params: { id: string };
}) {
  const course = await getCourse(params.id);

  if (!course) {
    notFound();
  }

  return (
    <div className="container mx-auto py-8">
      <CourseDetail course={course} />
    </div>
  );
}
```

## Performance Optimization

### Code Splitting and Lazy Loading

```typescript
// Lazy loading components
const CoursePlayer = lazy(() => import("@/components/course/CoursePlayer"));
const VideoPlayer = lazy(() => import("@/components/media/VideoPlayer"));

export const CoursePage: React.FC = () => {
  return (
    <div>
      <Suspense fallback={<CoursePlayerSkeleton />}>
        <CoursePlayer />
      </Suspense>
    </div>
  );
};

// Dynamic imports for heavy libraries
const loadChartingLibrary = () => import("chart.js");

export const AnalyticsChart: React.FC = () => {
  const [Chart, setChart] = useState<typeof import("chart.js") | null>(null);

  useEffect(() => {
    loadChartingLibrary().then(setChart);
  }, []);

  if (!Chart) {
    return <div>Loading chart...</div>;
  }

  return <Chart.Chart {...chartProps} />;
};
```

### Image Optimization

```typescript
// Next.js Image optimization
import Image from "next/image";

export const CourseCard: React.FC<CourseCardProps> = ({ course }) => {
  return (
    <div className="course-card">
      <Image
        src={course.thumbnail}
        alt={course.title}
        width={300}
        height={200}
        priority={course.featured}
        placeholder="blur"
        blurDataURL="data:image/jpeg;base64,..."
        className="rounded-lg object-cover"
      />
      <div className="p-4">
        <h3>{course.title}</h3>
        <p>{course.description}</p>
      </div>
    </div>
  );
};
```

## API Integration

### Type-Safe API Client

```typescript
// API client with type safety
export class ApiClient {
  private baseURL: string;
  private token: string | null = null;

  constructor(baseURL: string) {
    this.baseURL = baseURL;
  }

  setToken(token: string) {
    this.token = token;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const url = `${this.baseURL}${endpoint}`;

    const config: RequestInit = {
      headers: {
        "Content-Type": "application/json",
        ...(this.token && { Authorization: `Bearer ${this.token}` }),
        ...options.headers,
      },
      ...options,
    };

    const response = await fetch(url, config);

    if (!response.ok) {
      const error = await response.json();
      throw new ApiError(error.message, response.status);
    }

    return response.json();
  }

  // Courses API
  async getCourses(filters?: CourseFilters): Promise<ApiResponse<Course[]>> {
    const searchParams = new URLSearchParams();
    if (filters) {
      Object.entries(filters).forEach(([key, value]) => {
        if (value !== undefined) {
          searchParams.append(key, String(value));
        }
      });
    }

    return this.request(`/courses?${searchParams}`);
  }

  async getCourse(id: string): Promise<ApiResponse<Course>> {
    return this.request(`/courses/${id}`);
  }

  async enrollInCourse(courseId: string): Promise<ApiResponse<Enrollment>> {
    return this.request(`/courses/${courseId}/enroll`, {
      method: "POST",
    });
  }
}
```

## Testing Strategy

### Component Testing

```typescript
// Component test example
describe("CourseCard", () => {
  const mockCourse: Course = {
    id: "1",
    title: "React Fundamentals",
    description: "Learn React basics",
    price: 99.99,
    thumbnail: "/images/course-1.jpg",
  };

  it("renders course information correctly", () => {
    render(<CourseCard course={mockCourse} />);

    expect(screen.getByText("React Fundamentals")).toBeInTheDocument();
    expect(screen.getByText("Learn React basics")).toBeInTheDocument();
    expect(screen.getByText("$99.99")).toBeInTheDocument();
  });

  it("calls onEnroll when enroll button is clicked", async () => {
    const onEnroll = jest.fn();
    render(<CourseCard course={mockCourse} onEnroll={onEnroll} />);

    const enrollButton = screen.getByRole("button", { name: /enroll/i });
    await userEvent.click(enrollButton);

    expect(onEnroll).toHaveBeenCalledWith(mockCourse.id);
  });
});
```

### E2E Testing

```typescript
// Playwright E2E test
test.describe("Course Enrollment Flow", () => {
  test("user can browse and enroll in a course", async ({ page }) => {
    // Login
    await page.goto("/login");
    await page.fill("[data-testid=email]", "student@example.com");
    await page.fill("[data-testid=password]", "password");
    await page.click("[data-testid=login-button]");

    // Browse courses
    await page.click("[data-testid=courses-nav]");
    await expect(page).toHaveURL("/courses");

    // Select course
    const firstCourse = page.locator("[data-testid=course-card]").first();
    await firstCourse.click();

    // Enroll
    await page.click("[data-testid=enroll-button]");
    await expect(
      page.locator("[data-testid=enrollment-success]")
    ).toBeVisible();
  });
});
```

## Build and Deployment

### Next.js Configuration

```javascript
// next.config.js
/** @type {import('next').NextConfig} */
const nextConfig = {
  experimental: {
    appDir: true,
  },
  images: {
    domains: ["cdn.sphere-elearning.com", "storage.googleapis.com"],
    formats: ["image/webp", "image/avif"],
  },
  env: {
    CUSTOM_KEY: process.env.CUSTOM_KEY,
  },
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${process.env.API_URL}/api/:path*`,
      },
    ];
  },
  webpack: (config, { dev, isServer }) => {
    if (!dev && !isServer) {
      // Bundle analyzer in production
      config.optimization.splitChunks = {
        chunks: "all",
        cacheGroups: {
          vendor: {
            test: /[\\/]node_modules[\\/]/,
            name: "vendors",
            priority: 10,
          },
        },
      };
    }
    return config;
  },
};

module.exports = nextConfig;
```

### Docker Configuration

```dockerfile
# Frontend Dockerfile
FROM node:18-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --only=production

FROM node:18-alpine AS builder
WORKDIR /app
COPY . .
COPY --from=deps /app/node_modules ./node_modules
RUN npm run build

FROM node:18-alpine AS runner
WORKDIR /app

ENV NODE_ENV production

RUN addgroup -g 1001 -S nodejs
RUN adduser -S nextjs -u 1001

COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

USER nextjs

EXPOSE 3000

ENV PORT 3000

CMD ["node", "server.js"]
```

This frontend architecture provides a modern, scalable, and maintainable foundation for the e-learning platform with excellent user experience and developer productivity.
