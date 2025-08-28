# Component Architecture

## Introduction

The component architecture for the e-learning platform follows a systematic approach to building reusable, maintainable, and accessible UI components. This document outlines the component hierarchy, design patterns, and implementation strategies.

## Component Hierarchy

```mermaid
graph TB
    subgraph "Layout Components"
        Header[Header]
        Sidebar[Sidebar]
        Footer[Footer]
        PageLayout[Page Layout]
    end

    subgraph "Core UI Components"
        Button[Button]
        Input[Input]
        Modal[Modal]
        Card[Card]
        Tabs[Tabs]
    end

    subgraph "Feature Components"
        CourseCard[Course Card]
        LessonPlayer[Lesson Player]
        AssessmentForm[Assessment Form]
        ProgressBar[Progress Bar]
    end

    subgraph "Page Components"
        CoursePage[Course Page]
        ClassroomPage[Classroom Page]
        ProfilePage[Profile Page]
    end

    PageLayout --> Header
    PageLayout --> Sidebar
    PageLayout --> Footer
    CoursePage --> CourseCard
    CoursePage --> Button
    CourseCard --> Card
    ClassroomPage --> LessonPlayer
    AssessmentForm --> Input
    AssessmentForm --> Button
```

## Core UI Components

### Button Component

```typescript
// components/ui/Button.tsx
interface ButtonProps {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'destructive';
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl';
  loading?: boolean;
  disabled?: boolean;
  children: React.ReactNode;
  onClick?: () => void;
  className?: string;
}

export const Button: React.FC<ButtonProps> = ({
  variant = 'primary',
  size = 'md',
  loading = false,
  disabled = false,
  children,
  onClick,
  className,
  ...props
}) => {
  const baseStyles = 'inline-flex items-center justify-center font-medium rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2';

  const variants = {
    primary: 'bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500',
    secondary: 'bg-gray-200 text-gray-900 hover:bg-gray-300 focus:ring-gray-500',
    outline: 'border border-gray-300 text-gray-700 hover:bg-gray-50 focus:ring-gray-500',
    ghost: 'text-gray-600 hover:text-gray-900 hover:bg-gray-100 focus:ring-gray-500',
    destructive: 'bg-red-600 text-white hover:bg-red-700 focus:ring-red-500'
  };

  const sizes = {
    xs: 'px-2.5 py-1.5 text-xs',
    sm: 'px-3 py-2 text-sm',
    md: 'px-4 py-2.5 text-sm',
    lg: 'px-6 py-3 text-base',
    xl: 'px-8 py-4 text-lg'
  };

  return (
    <button
      className={cn(
        baseStyles,
        variants[variant],
        sizes[size],
        loading && 'opacity-50 cursor-not-allowed',
        disabled && 'opacity-50 cursor-not-allowed',
        className
      )}
      disabled={disabled || loading}
      onClick={onClick}
      {...props}
    >
      {loading && <Spinner className="mr-2 h-4 w-4" />}
      {children}
    </button>
  );
};
```

### Input Component

```typescript
// components/ui/Input.tsx
interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  helperText?: string;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
}

export const Input: React.FC<InputProps> = ({
  label,
  error,
  helperText,
  leftIcon,
  rightIcon,
  className,
  ...props
}) => {
  return (
    <div className="space-y-1">
      {label && (
        <label className="block text-sm font-medium text-gray-700">
          {label}
          {props.required && <span className="text-red-500 ml-1">*</span>}
        </label>
      )}

      <div className="relative">
        {leftIcon && (
          <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
            {leftIcon}
          </div>
        )}

        <input
          className={cn(
            'block w-full rounded-md border-gray-300 shadow-sm',
            'focus:border-blue-500 focus:ring-blue-500',
            leftIcon && 'pl-10',
            rightIcon && 'pr-10',
            error && 'border-red-300 focus:border-red-500 focus:ring-red-500',
            className
          )}
          {...props}
        />

        {rightIcon && (
          <div className="absolute inset-y-0 right-0 pr-3 flex items-center">
            {rightIcon}
          </div>
        )}
      </div>

      {error && <p className="text-sm text-red-600">{error}</p>}
      {helperText && !error && <p className="text-sm text-gray-500">{helperText}</p>}
    </div>
  );
};
```

### Card Component

```typescript
// components/ui/Card.tsx
interface CardProps {
  children: React.ReactNode;
  variant?: 'default' | 'outlined' | 'elevated';
  padding?: 'none' | 'sm' | 'md' | 'lg';
  className?: string;
}

export const Card: React.FC<CardProps> = ({
  children,
  variant = 'default',
  padding = 'md',
  className
}) => {
  const variants = {
    default: 'bg-white border border-gray-200 shadow-sm',
    outlined: 'bg-white border-2 border-gray-200',
    elevated: 'bg-white shadow-lg'
  };

  const paddings = {
    none: '',
    sm: 'p-4',
    md: 'p-6',
    lg: 'p-8'
  };

  return (
    <div className={cn('rounded-lg', variants[variant], paddings[padding], className)}>
      {children}
    </div>
  );
};
```

## Feature Components

### Course Card Component

```typescript
// components/course/CourseCard.tsx
interface CourseCardProps {
  course: Course;
  onEnroll?: (courseId: string) => void;
  onViewDetails?: (courseId: string) => void;
  showActions?: boolean;
}

export const CourseCard: React.FC<CourseCardProps> = ({
  course,
  onEnroll,
  onViewDetails,
  showActions = true
}) => {
  return (
    <Card className="hover:shadow-md transition-shadow duration-200">
      <div className="aspect-video relative mb-4">
        <Image
          src={course.thumbnail || '/placeholder-course.jpg'}
          alt={course.title}
          fill
          className="object-cover rounded-md"
        />
        {course.difficulty && (
          <Badge
            variant="secondary"
            className="absolute top-2 right-2"
          >
            {course.difficulty}
          </Badge>
        )}
      </div>

      <div>
        <h3 className="text-lg font-semibold mb-2">{course.title}</h3>
        <p className="text-gray-600 text-sm mb-3 line-clamp-2">
          {course.description}
        </p>

        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center space-x-2">
            <Avatar size="sm">
              <AvatarImage src={course.instructor.avatar} />
              <AvatarFallback>{course.instructor.name.charAt(0)}</AvatarFallback>
            </Avatar>
            <span className="text-sm text-gray-600">{course.instructor.name}</span>
          </div>

          <div className="flex items-center space-x-1">
            <Star className="h-4 w-4 fill-yellow-400 text-yellow-400" />
            <span className="text-sm text-gray-600">{course.rating}</span>
          </div>
        </div>

        {showActions && (
          <div className="flex space-x-2">
            {course.isEnrolled ? (
              <Button
                variant="outline"
                size="sm"
                className="flex-1"
                onClick={() => onViewDetails?.(course.id)}
              >
                Continue Learning
              </Button>
            ) : (
              <Button
                variant="primary"
                size="sm"
                className="flex-1"
                onClick={() => onEnroll?.(course.id)}
              >
                Enroll Now
              </Button>
            )}

            <Button
              variant="ghost"
              size="sm"
              onClick={() => onViewDetails?.(course.id)}
            >
              <Info className="h-4 w-4" />
            </Button>
          </div>
        )}
      </div>
    </Card>
  );
};
```

## Layout Components

### Page Layout Component

```typescript
// components/layout/PageLayout.tsx
interface PageLayoutProps {
  children: React.ReactNode;
  title?: string;
  description?: string;
  showSidebar?: boolean;
  sidebarContent?: React.ReactNode;
}

export const PageLayout: React.FC<PageLayoutProps> = ({
  children,
  title,
  description,
  showSidebar = false,
  sidebarContent
}) => {
  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <div className="flex">
        {showSidebar && (
          <aside className="w-64 bg-white shadow-sm">
            <div className="p-6">
              {sidebarContent}
            </div>
          </aside>
        )}

        <main className={cn('flex-1', showSidebar ? 'ml-0' : '')}>
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
            {(title || description) && (
              <div className="mb-8">
                {title && (
                  <h1 className="text-3xl font-bold text-gray-900 mb-2">
                    {title}
                  </h1>
                )}
                {description && (
                  <p className="text-lg text-gray-600">
                    {description}
                  </p>
                )}
              </div>
            )}

            {children}
          </div>
        </main>
      </div>
    </div>
  );
};
```

## Component Composition Patterns

### Compound Components

```typescript
// components/ui/Tabs.tsx
interface TabsContextType {
  activeTab: string;
  setActiveTab: (tab: string) => void;
}

const TabsContext = createContext<TabsContextType | null>(null);

export const Tabs: React.FC<{
  defaultValue?: string;
  value?: string;
  onValueChange?: (value: string) => void;
  children: React.ReactNode;
}> = ({ defaultValue, value, onValueChange, children }) => {
  const [activeTab, setActiveTab] = useState(defaultValue || '');

  const handleTabChange = (tab: string) => {
    if (value === undefined) {
      setActiveTab(tab);
    }
    onValueChange?.(tab);
  };

  const contextValue = {
    activeTab: value !== undefined ? value : activeTab,
    setActiveTab: handleTabChange
  };

  return (
    <TabsContext.Provider value={contextValue}>
      <div className="tabs">
        {children}
      </div>
    </TabsContext.Provider>
  );
};

export const TabsList: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  return (
    <div className="flex border-b border-gray-200">
      {children}
    </div>
  );
};

export const TabsTrigger: React.FC<{
  value: string;
  children: React.ReactNode;
}> = ({ value, children }) => {
  const context = useContext(TabsContext);
  if (!context) throw new Error('TabsTrigger must be used within Tabs');

  const { activeTab, setActiveTab } = context;

  return (
    <button
      className={cn(
        'px-4 py-2 text-sm font-medium border-b-2 transition-colors',
        activeTab === value
          ? 'border-blue-500 text-blue-600'
          : 'border-transparent text-gray-500 hover:text-gray-700'
      )}
      onClick={() => setActiveTab(value)}
    >
      {children}
    </button>
  );
};
```

## Accessibility Implementation

### Keyboard Navigation

```typescript
// hooks/useKeyboardNavigation.ts
export const useKeyboardNavigation = (
  items: React.RefObject<HTMLElement>[],
  options: {
    loop?: boolean;
    orientation?: 'horizontal' | 'vertical';
  } = {}
) => {
  const { loop = true, orientation = 'horizontal' } = options;
  const [currentIndex, setCurrentIndex] = useState(0);

  const handleKeyDown = useCallback((event: KeyboardEvent) => {
    const nextKey = orientation === 'horizontal' ? 'ArrowRight' : 'ArrowDown';
    const prevKey = orientation === 'horizontal' ? 'ArrowLeft' : 'ArrowUp';

    switch (event.key) {
      case nextKey:
        event.preventDefault();
        setCurrentIndex(prev => {
          const next = prev + 1;
          return next >= items.length ? (loop ? 0 : prev) : next;
        });
        break;

      case prevKey:
        event.preventDefault();
        setCurrentIndex(prev => {
          const next = prev - 1;
          return next < 0 ? (loop ? items.length - 1 : 0) : next;
        });
        break;

      case 'Home':
        event.preventDefault();
        setCurrentIndex(0);
        break;

      case 'End':
        event.preventDefault();
        setCurrentIndex(items.length - 1);
        break;
    }
  }, [items.length, loop, orientation]);

  useEffect(() => {
    items[currentIndex]?.current?.focus();
  }, [currentIndex, items]);

  return { currentIndex, handleKeyDown };
};
```

## Testing Components

### Component Testing Utilities

```typescript
// tests/utils/renderWithProviders.tsx
export const renderWithProviders = (
  ui: React.ReactElement,
  options: {
    initialEntries?: string[];
    user?: Partial<User>;
  } = {}
) => {
  const { initialEntries = ['/'], user = null } = options;

  const AllProviders: React.FC<{ children: React.ReactNode }> = ({ children }) => {
    return (
      <MemoryRouter initialEntries={initialEntries}>
        <QueryClientProvider client={createTestQueryClient()}>
          <AuthProvider initialUser={user}>
            {children}
          </AuthProvider>
        </QueryClientProvider>
      </MemoryRouter>
    );
  };

  return render(ui, {
    wrapper: AllProviders,
    ...options
  });
};
```

### Component Test Example

```typescript
// components/course/CourseCard.test.tsx
describe('CourseCard', () => {
  const mockCourse = {
    id: '1',
    title: 'React Fundamentals',
    description: 'Learn the basics of React',
    thumbnail: '/course-thumbnail.jpg',
    instructor: {
      name: 'John Doe',
      avatar: '/instructor-avatar.jpg'
    },
    rating: 4.5,
    difficulty: 'Beginner',
    isEnrolled: false
  };

  it('should render course information correctly', () => {
    renderWithProviders(<CourseCard course={mockCourse} />);

    expect(screen.getByText('React Fundamentals')).toBeInTheDocument();
    expect(screen.getByText('Learn the basics of React')).toBeInTheDocument();
    expect(screen.getByText('John Doe')).toBeInTheDocument();
    expect(screen.getByText('Beginner')).toBeInTheDocument();
  });

  it('should call onEnroll when enroll button is clicked', async () => {
    const onEnroll = jest.fn();
    renderWithProviders(<CourseCard course={mockCourse} onEnroll={onEnroll} />);

    const enrollButton = screen.getByRole('button', { name: /enroll now/i });
    await user.click(enrollButton);

    expect(onEnroll).toHaveBeenCalledWith(mockCourse.id);
  });
});
```

## Performance Optimization

### Component Memoization

```typescript
// Optimized component with proper memoization
export const CourseCard = memo<CourseCardProps>(
  ({ course, onEnroll, onViewDetails }) => {
    // Memoize expensive calculations
    const rating = useMemo(() => {
      return Math.round(course.rating * 10) / 10;
    }, [course.rating]);

    // Memoize event handlers
    const handleEnroll = useCallback(() => {
      onEnroll?.(course.id);
    }, [course.id, onEnroll]);

    const handleViewDetails = useCallback(() => {
      onViewDetails?.(course.id);
    }, [course.id, onViewDetails]);

    return (
      // Component JSX
    );
  },
  // Custom comparison function
  (prevProps, nextProps) => {
    return (
      prevProps.course.id === nextProps.course.id &&
      prevProps.course.title === nextProps.course.title &&
      prevProps.course.isEnrolled === nextProps.course.isEnrolled
    );
  }
);
```

## Best Practices

### Component Design Principles

1. **Single Responsibility**: Each component should have one clear purpose
2. **Composition over Inheritance**: Favor composition patterns
3. **Props Interface**: Well-defined TypeScript interfaces
4. **Accessibility First**: Built-in accessibility features
5. **Performance**: Optimized for rendering performance

### Naming Conventions

- **Components**: PascalCase (e.g., `CourseCard`)
- **Props Interfaces**: PascalCase with Props suffix (e.g., `CourseCardProps`)
- **Event Handlers**: on + Action pattern (e.g., `onEnroll`, `onViewDetails`)
- **CSS Classes**: kebab-case following Tailwind conventions

## Conclusion

The component architecture provides a scalable and maintainable foundation for building user interfaces. The combination of reusable core components, feature-specific components, and layout components supports rapid development while maintaining consistency and quality across the application.
