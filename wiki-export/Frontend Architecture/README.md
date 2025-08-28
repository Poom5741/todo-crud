# Frontend Architecture

## Introduction

The Sphere E-learning platform frontend is built using modern React patterns with Next.js, implementing a scalable and maintainable architecture. The frontend consists of two main applications: the user-facing frontend and the administrative frontoffice, both sharing common components and design systems.

## Architecture Overview

```mermaid
graph TB
    subgraph "Frontend Applications"
        FE[Frontend App<br/>User Interface]
        FO[Frontoffice App<br/>Admin Interface]
    end

    subgraph "Shared Architecture"
        COMP[Component Library]
        HOOKS[Custom Hooks]
        UTILS[Utility Functions]
        TYPES[Type Definitions]
    end

    subgraph "State Management"
        CTX[React Context]
        TQ[TanStack Query]
        LOCAL[Local State]
    end

    subgraph "API Layer"
        SERVICES[API Services]
        CLIENTS[HTTP Clients]
        INTERCEPTORS[Interceptors]
    end

    subgraph "Styling System"
        TAILWIND[Tailwind CSS]
        TOKENS[Design Tokens]
        THEMES[Theme System]
    end

    FE --> COMP
    FO --> COMP
    FE --> HOOKS
    FO --> HOOKS
    COMP --> CTX
    COMP --> TQ
    HOOKS --> SERVICES
    SERVICES --> CLIENTS
    COMP --> TAILWIND
    TAILWIND --> TOKENS
```

## Application Structure

### Frontend Application (User Interface)

The main user-facing application provides:

- **Course Browsing**: Explore available courses and content
- **Learning Experience**: Interactive classroom with video, text, and assessments
- **Assessment Taking**: Comprehensive exam and quiz functionality
- **Progress Tracking**: Real-time progress monitoring and achievements
- **User Profile**: Personal dashboard and account management

### Frontoffice Application (Administrative Interface)

The administrative interface provides:

- **Content Management**: Course and lesson creation and editing
- **User Administration**: User management and role assignments
- **Assessment Configuration**: Exam and question management
- **Analytics**: Reporting and performance monitoring
- **System Configuration**: Platform settings and feature toggles

## Technology Stack

### Core Technologies

- **React 18+**: Modern React with Concurrent Features
- **Next.js 13+**: App Router with Server Components
- **TypeScript**: Type safety and enhanced developer experience
- **Tailwind CSS**: Utility-first styling framework

### State Management

- **React Context**: Global application state
- **TanStack Query**: Server state management with caching
- **Custom Hooks**: Reusable state logic and side effects
- **Local State**: Component-specific state with useState/useReducer

### Build and Development

- **Turbo**: Monorepo management and incremental builds
- **SWC**: Fast TypeScript/JavaScript compiler
- **Hot Module Replacement**: Development experience optimization
- **ESLint + Prettier**: Code quality and formatting

## Key Architecture Components

### 1. Component Architecture

Comprehensive component system with:

- **Core UI Components**: Reusable building blocks (buttons, inputs, modals)
- **Feature Components**: Domain-specific components (course cards, assessment players)
- **Layout Components**: Page structure and navigation
- **Form Components**: Comprehensive form handling with validation

[→ Detailed Component Architecture](./Component%20Architecture/README.md)

### 2. State Management

Multi-layered state management approach:

- **Authentication Context**: User session and permissions
- **Classroom Context**: Learning session state
- **Server State**: API data caching and synchronization
- **UI State**: Component and application UI state

[→ Detailed State Management](./State%20Management/README.md)

### 3. API Integration

Robust API integration layer:

- **Service Architecture**: Organized API service classes
- **Authentication Integration**: JWT token management
- **Error Handling**: Comprehensive error handling strategy
- **Data Transformation**: Request/response data processing

[→ Detailed API Integration](./API%20Integration/README.md)

### 4. UI Design System

Comprehensive design system:

- **Design Tokens**: Consistent spacing, colors, typography
- **Component Specifications**: Standardized component variants
- **Theme System**: Dark/light mode support
- **Responsive Design**: Mobile-first responsive patterns

[→ Detailed UI Design System](./UI%20Design%20System/README.md)

### 5. Performance Optimization

Performance-focused architecture:

- **Code Splitting**: Route and component-based splitting
- **Lazy Loading**: On-demand component and asset loading
- **Caching Strategies**: Multi-level caching implementation
- **Bundle Optimization**: Build-time optimizations

[→ Detailed Performance Optimization](./Performance%20Optimization/README.md)

## Monorepo Structure

```
front/
├── apps/
│   ├── frontend/           # User-facing application
│   │   ├── src/
│   │   │   ├── app/        # Next.js App Router pages
│   │   │   ├── components/ # Application-specific components
│   │   │   ├── contexts/   # React Contexts
│   │   │   ├── hooks/      # Custom hooks
│   │   │   ├── services/   # API services
│   │   │   └── types/      # TypeScript definitions
│   │   ├── public/         # Static assets
│   │   └── next.config.js  # Next.js configuration
│   └── frontoffice/        # Administrative application
│       └── src/            # Similar structure to frontend
├── packages/               # Shared packages (future)
├── package.json           # Root package.json
└── turbo.json            # Turbo configuration
```

## Development Patterns

### Component Development

```typescript
// Example component with TypeScript and Tailwind
interface CourseCardProps {
  course: Course;
  onEnroll: (courseId: string) => void;
  className?: string;
}

export const CourseCard: React.FC<CourseCardProps> = ({
  course,
  onEnroll,
  className,
}) => {
  const { mutate: enrollInCourse, isLoading } = useEnrollMutation();

  const handleEnroll = () => {
    enrollInCourse(course.id, {
      onSuccess: () => onEnroll(course.id),
    });
  };

  return (
    <div className={cn("bg-white rounded-lg shadow-md p-6", className)}>
      <h3 className="text-xl font-semibold mb-2">{course.title}</h3>
      <p className="text-gray-600 mb-4">{course.description}</p>
      <Button onClick={handleEnroll} loading={isLoading} className="w-full">
        Enroll Now
      </Button>
    </div>
  );
};
```

### Hook Pattern

```typescript
// Custom hook for course management
export const useCourseManagement = () => {
  const queryClient = useQueryClient();

  const courses = useQuery({
    queryKey: ["courses"],
    queryFn: () => courseService.getCourses(),
  });

  const enrollMutation = useMutation({
    mutationFn: (courseId: string) => courseService.enroll(courseId),
    onSuccess: () => {
      queryClient.invalidateQueries(["courses"]);
      toast.success("Enrolled successfully!");
    },
  });

  return {
    courses: courses.data || [],
    isLoading: courses.isLoading,
    enroll: enrollMutation.mutate,
    isEnrolling: enrollMutation.isLoading,
  };
};
```

### Context Pattern

```typescript
// Authentication context with type safety
interface AuthContextType {
  user: User | null;
  isLoggedIn: boolean;
  login: (credentials: LoginCredentials) => Promise<void>;
  logout: () => void;
}

export const AuthContext = createContext<AuthContextType | null>(null);

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return context;
};
```

## Routing Architecture

### Next.js App Router Structure

```
src/app/
├── (auth)/
│   ├── login/
│   └── register/
├── courses/
│   ├── [id]/
│   └── page.tsx
├── classroom/
│   └── [courseId]/
│       └── [lessonId]/
├── profile/
└── layout.tsx
```

### Route Protection

```typescript
// Route protection middleware
export async function middleware(request: NextRequest) {
  const token = request.cookies.get("auth-token")?.value;

  if (!token && isProtectedRoute(request.nextUrl.pathname)) {
    return NextResponse.redirect(new URL("/login", request.url));
  }

  return NextResponse.next();
}
```

## Data Fetching Patterns

### Server Components (Next.js 13+)

```typescript
// Server Component for initial data loading
export default async function CoursePage({
  params,
}: {
  params: { id: string };
}) {
  const course = await courseService.getCourse(params.id);

  return (
    <div>
      <CourseHeader course={course} />
      <CourseContent courseId={params.id} />
    </div>
  );
}
```

### Client Components with TanStack Query

```typescript
// Client Component for interactive features
"use client";

export const CourseContent: React.FC<{ courseId: string }> = ({ courseId }) => {
  const { data: modules, isLoading } = useQuery({
    queryKey: ["course-modules", courseId],
    queryFn: () => courseService.getModules(courseId),
  });

  if (isLoading) return <CourseContentSkeleton />;

  return (
    <div>
      {modules?.map((module) => (
        <ModuleCard key={module.id} module={module} />
      ))}
    </div>
  );
};
```

## Error Handling

### Error Boundaries

```typescript
// Global error boundary for unhandled errors
export class GlobalErrorBoundary extends Component<Props, State> {
  static getDerivedStateFromError(error: Error): State {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: ErrorInfo) {
    console.error("Global error:", error, errorInfo);
    // Report to error tracking service
  }

  render() {
    if (this.state.hasError) {
      return <ErrorFallback error={this.state.error} />;
    }

    return this.props.children;
  }
}
```

### API Error Handling

```typescript
// Centralized API error handling
export const useErrorHandler = () => {
  return useCallback((error: ApiError) => {
    if (error.status === 401) {
      // Handle authentication errors
      authService.logout();
      router.push("/login");
    } else if (error.status >= 500) {
      // Handle server errors
      toast.error("Server error. Please try again later.");
    } else {
      // Handle client errors
      toast.error(error.message);
    }
  }, []);
};
```

## Testing Strategy

### Component Testing

```typescript
// Component test with React Testing Library
describe("CourseCard", () => {
  it("should render course information correctly", () => {
    const mockCourse = createMockCourse();
    const onEnroll = jest.fn();

    render(<CourseCard course={mockCourse} onEnroll={onEnroll} />);

    expect(screen.getByText(mockCourse.title)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /enroll/i })).toBeInTheDocument();
  });

  it("should call onEnroll when button is clicked", async () => {
    const mockCourse = createMockCourse();
    const onEnroll = jest.fn();

    render(<CourseCard course={mockCourse} onEnroll={onEnroll} />);

    await user.click(screen.getByRole("button", { name: /enroll/i }));

    expect(onEnroll).toHaveBeenCalledWith(mockCourse.id);
  });
});
```

### E2E Testing

```typescript
// Playwright E2E test
test("user can enroll in a course", async ({ page }) => {
  await page.goto("/courses");

  await page.click('[data-testid="course-card"]:first-child .enroll-button');

  await expect(page.locator(".success-message")).toBeVisible();
  await expect(page.locator(".enrollment-status")).toContainText("Enrolled");
});
```

## Build and Deployment

### Build Configuration

```javascript
// next.config.js
const nextConfig = {
  experimental: {
    appDir: true,
  },
  images: {
    domains: ["cdn.example.com"],
  },
  async headers() {
    return [
      {
        source: "/_next/static/(.*)",
        headers: [
          {
            key: "Cache-Control",
            value: "public, max-age=31536000, immutable",
          },
        ],
      },
    ];
  },
};
```

### Environment Configuration

```bash
# Development environment variables
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_BACKOFFICE_API_URL=http://localhost:8090
NEXT_PUBLIC_ENVIRONMENT=development

# Production environment variables
NEXT_PUBLIC_API_URL=https://api.sphere-elearning.com
NEXT_PUBLIC_BACKOFFICE_API_URL=https://backoffice-api.sphere-elearning.com
NEXT_PUBLIC_ENVIRONMENT=production
```

## Performance Considerations

### Bundle Analysis

- **Next.js Bundle Analyzer**: Regular bundle size monitoring
- **Code Splitting**: Automatic route-based splitting
- **Dynamic Imports**: Component-level lazy loading
- **Tree Shaking**: Automatic unused code elimination

### Runtime Performance

- **React Concurrent Features**: Suspense and transitions
- **Virtualization**: Large list rendering optimization
- **Memoization**: Strategic use of useMemo and useCallback
- **Image Optimization**: Next.js automatic image optimization

## Security Implementation

### Client-Side Security

- **XSS Prevention**: Input sanitization and CSP headers
- **Token Storage**: Secure token storage patterns
- **HTTPS Only**: Enforce HTTPS in production
- **Environment Variables**: Secure configuration management

## Conclusion

The frontend architecture provides a solid foundation for building scalable, maintainable, and performant user interfaces. The combination of modern React patterns, TypeScript, and Next.js features ensures excellent developer experience while delivering optimal user experience. The modular architecture supports both current requirements and future enhancements.
