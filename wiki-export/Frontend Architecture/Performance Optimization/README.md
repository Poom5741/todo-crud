# Frontend Performance Optimization

## Overview

This document outlines comprehensive performance optimization strategies for the frontend applications in the Sphere E-learning platform, focusing on React/Next.js best practices, bundle optimization, runtime performance, and user experience enhancements.

## Performance Architecture

```mermaid
graph TB
    subgraph "Build Time Optimization"
        BUNDLE[Bundle Splitting]
        TREE[Tree Shaking]
        MINIFY[Minification]
        COMPRESS[Compression]
    end

    subgraph "Runtime Optimization"
        LAZY[Lazy Loading]
        MEMO[Memoization]
        VIRTUAL[Virtualization]
        PREFETCH[Prefetching]
    end

    subgraph "Network Optimization"
        CDN[CDN Distribution]
        CACHE[Caching Strategy]
        HTTP2[HTTP/2 Push]
        PRELOAD[Resource Preloading]
    end

    subgraph "Rendering Optimization"
        SSR[Server-Side Rendering]
        ISR[Incremental Static Regeneration]
        STREAM[Streaming]
        CONCURRENT[Concurrent Features]
    end

    BUNDLE --> LAZY
    TREE --> MEMO
    LAZY --> CDN
    MEMO --> SSR
    CDN --> STREAM
    SSR --> CONCURRENT
```

## Code Splitting and Bundle Optimization

### Route-Based Code Splitting

```typescript
// pages/_app.tsx
import dynamic from "next/dynamic";
import { Suspense } from "react";

// Lazy load heavy pages
const DashboardPage = dynamic(() => import("../pages/dashboard"), {
  loading: () => <PageSkeleton />,
  ssr: false, // Disable SSR for client-only pages
});

const ClassroomPage = dynamic(
  () => import("../pages/classroom/[courseId]/[lessonId]"),
  {
    loading: () => <ClassroomSkeleton />,
  }
);

// Component-level code splitting
const VideoPlayer = dynamic(() => import("../components/VideoPlayer"), {
  loading: () => <VideoPlayerSkeleton />,
  ssr: false,
});

const CourseAnalytics = dynamic(() => import("../components/CourseAnalytics"), {
  loading: () => <div>Loading analytics...</div>,
});
```

### Bundle Analysis and Optimization

```javascript
// next.config.js
const withBundleAnalyzer = require("@next/bundle-analyzer")({
  enabled: process.env.ANALYZE === "true",
});

module.exports = withBundleAnalyzer({
  experimental: {
    optimizeCss: true,
    scrollRestoration: true,
  },

  webpack: (config, { buildId, dev, isServer, defaultLoaders, webpack }) => {
    // Optimize bundle splitting
    if (!isServer) {
      config.optimization.splitChunks.cacheGroups = {
        ...config.optimization.splitChunks.cacheGroups,

        // Vendor chunks
        vendor: {
          test: /[\\/]node_modules[\\/]/,
          name: "vendors",
          priority: 10,
          chunks: "all",
        },

        // Common chunks
        common: {
          name: "common",
          minChunks: 2,
          priority: 5,
          chunks: "all",
          enforce: true,
        },

        // React chunk
        react: {
          test: /[\\/]node_modules[\\/](react|react-dom)[\\/]/,
          name: "react",
          chunks: "all",
          priority: 20,
        },

        // UI library chunk
        ui: {
          test: /[\\/]node_modules[\\/](@mui|@headlessui|@heroicons)[\\/]/,
          name: "ui-libs",
          chunks: "all",
          priority: 15,
        },
      };
    }

    // Tree shaking optimization
    config.optimization.usedExports = true;
    config.optimization.sideEffects = false;

    return config;
  },

  // Compression
  compress: true,

  // Image optimization
  images: {
    domains: ["cdn.sphere-elearning.com"],
    formats: ["image/avif", "image/webp"],
    minimumCacheTTL: 86400,
    deviceSizes: [640, 750, 828, 1080, 1200, 1920, 2048, 3840],
  },
});
```

### Tree Shaking Optimization

```typescript
// utils/optimizedImports.ts
// ❌ Bad: Imports entire library
import * as lodash from "lodash";

// ✅ Good: Import only what you need
import { debounce, throttle } from "lodash-es";

// ❌ Bad: Import entire icon set
import * as Icons from "@heroicons/react/24/outline";

// ✅ Good: Import specific icons
import {
  AcademicCapIcon,
  BookOpenIcon,
  PlayIcon,
} from "@heroicons/react/24/outline";

// Custom barrel exports optimization
// utils/index.ts
export { debounce, throttle } from "lodash-es";
export { formatDate, parseDate } from "./dateUtils";
export { apiClient } from "./apiClient";
// Don't use export * from './someModule'; as it prevents tree shaking
```

## React Performance Optimization

### Memoization Strategies

```typescript
// components/CourseList.tsx
import { memo, useMemo, useCallback } from "react";

interface CourseListProps {
  courses: Course[];
  filters: CourseFilters;
  onCourseSelect: (course: Course) => void;
}

export const CourseList = memo<CourseListProps>(
  ({ courses, filters, onCourseSelect }) => {
    // Memoize expensive calculations
    const filteredCourses = useMemo(() => {
      return courses.filter((course) => {
        if (filters.category && course.category !== filters.category)
          return false;
        if (filters.difficulty && course.difficulty !== filters.difficulty)
          return false;
        if (filters.search) {
          const searchLower = filters.search.toLowerCase();
          return (
            course.title.toLowerCase().includes(searchLower) ||
            course.description.toLowerCase().includes(searchLower)
          );
        }
        return true;
      });
    }, [courses, filters]);

    // Memoize event handlers
    const handleCourseClick = useCallback(
      (course: Course) => {
        onCourseSelect(course);
      },
      [onCourseSelect]
    );

    return (
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {filteredCourses.map((course) => (
          <CourseCard
            key={course.id}
            course={course}
            onClick={handleCourseClick}
          />
        ))}
      </div>
    );
  },
  (prevProps, nextProps) => {
    // Custom comparison function
    return (
      prevProps.courses === nextProps.courses &&
      JSON.stringify(prevProps.filters) === JSON.stringify(nextProps.filters) &&
      prevProps.onCourseSelect === nextProps.onCourseSelect
    );
  }
);

CourseList.displayName = "CourseList";
```

### Virtual Scrolling for Large Lists

```typescript
// components/VirtualizedCourseGrid.tsx
import { FixedSizeGrid as Grid } from "react-window";
import { memo } from "react";

interface VirtualizedCourseGridProps {
  courses: Course[];
  containerHeight: number;
  containerWidth: number;
}

const ITEM_WIDTH = 300;
const ITEM_HEIGHT = 400;
const GAP_SIZE = 16;

const CourseGridItem = memo(({ columnIndex, rowIndex, style, data }: any) => {
  const { courses, columnsPerRow, onCourseSelect } = data;
  const index = rowIndex * columnsPerRow + columnIndex;
  const course = courses[index];

  if (!course) return null;

  return (
    <div
      style={{
        ...style,
        left: style.left + GAP_SIZE,
        top: style.top + GAP_SIZE,
        width: style.width - GAP_SIZE,
        height: style.height - GAP_SIZE,
      }}
    >
      <CourseCard course={course} onClick={() => onCourseSelect(course)} />
    </div>
  );
});

export const VirtualizedCourseGrid: React.FC<VirtualizedCourseGridProps> = ({
  courses,
  containerHeight,
  containerWidth,
}) => {
  const columnsPerRow = Math.floor(containerWidth / (ITEM_WIDTH + GAP_SIZE));
  const rowCount = Math.ceil(courses.length / columnsPerRow);

  const itemData = {
    courses,
    columnsPerRow,
    onCourseSelect: (course: Course) => {
      // Handle course selection
    },
  };

  return (
    <Grid
      columnCount={columnsPerRow}
      columnWidth={ITEM_WIDTH + GAP_SIZE}
      height={containerHeight}
      rowCount={rowCount}
      rowHeight={ITEM_HEIGHT + GAP_SIZE}
      width={containerWidth}
      itemData={itemData}
      overscanRowCount={2}
      overscanColumnCount={1}
    >
      {CourseGridItem}
    </Grid>
  );
};
```

### React Concurrent Features

```typescript
// components/SearchResults.tsx
import {
  useDeferredValue,
  useMemo,
  useTransition,
  startTransition,
} from "react";

export const SearchResults: React.FC = () => {
  const [query, setQuery] = useState("");
  const [isPending, startTransition] = useTransition();
  const deferredQuery = useDeferredValue(query);

  // Expensive search operation
  const searchResults = useMemo(() => {
    if (!deferredQuery) return [];

    return courses.filter(
      (course) =>
        course.title.toLowerCase().includes(deferredQuery.toLowerCase()) ||
        course.description.toLowerCase().includes(deferredQuery.toLowerCase())
    );
  }, [deferredQuery]);

  const handleSearchChange = (newQuery: string) => {
    // Update immediately for responsive UI
    setQuery(newQuery);

    // Defer expensive operations
    startTransition(() => {
      // Any expensive state updates
    });
  };

  return (
    <div>
      <SearchInput
        value={query}
        onChange={handleSearchChange}
        placeholder="Search courses..."
      />

      {isPending && <SearchSkeleton />}

      <Suspense fallback={<SearchSkeleton />}>
        <SearchResultsList results={searchResults} />
      </Suspense>
    </div>
  );
};
```

## Image and Asset Optimization

### Next.js Image Component Optimization

```typescript
// components/OptimizedCourseImage.tsx
import Image from "next/image";
import { useState } from "react";

interface OptimizedCourseImageProps {
  src: string;
  alt: string;
  priority?: boolean;
  sizes?: string;
  className?: string;
}

export const OptimizedCourseImage: React.FC<OptimizedCourseImageProps> = ({
  src,
  alt,
  priority = false,
  sizes = "(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw",
  className,
}) => {
  const [isLoading, setIsLoading] = useState(true);
  const [hasError, setHasError] = useState(false);

  return (
    <div className={`relative overflow-hidden ${className}`}>
      {!hasError ? (
        <Image
          src={src}
          alt={alt}
          fill
          priority={priority}
          sizes={sizes}
          quality={85}
          placeholder="blur"
          blurDataURL="/images/placeholder-blur.jpg"
          className={`
            object-cover transition-opacity duration-300
            ${isLoading ? "opacity-0" : "opacity-100"}
          `}
          onLoad={() => setIsLoading(false)}
          onError={() => {
            setHasError(true);
            setIsLoading(false);
          }}
        />
      ) : (
        <div className="w-full h-full bg-gray-200 flex items-center justify-center">
          <span className="text-gray-400">Failed to load image</span>
        </div>
      )}

      {isLoading && (
        <div className="absolute inset-0 bg-gray-200 animate-pulse" />
      )}
    </div>
  );
};

// Progressive image loading
export const ProgressiveImage: React.FC<{
  lowQualitySrc: string;
  highQualitySrc: string;
  alt: string;
}> = ({ lowQualitySrc, highQualitySrc, alt }) => {
  const [highQualityLoaded, setHighQualityLoaded] = useState(false);

  return (
    <div className="relative">
      {/* Low quality placeholder */}
      <Image
        src={lowQualitySrc}
        alt={alt}
        fill
        quality={20}
        className={`
          object-cover transition-opacity duration-300
          ${highQualityLoaded ? "opacity-0" : "opacity-100"}
        `}
      />

      {/* High quality image */}
      <Image
        src={highQualitySrc}
        alt={alt}
        fill
        quality={85}
        className={`
          object-cover transition-opacity duration-300
          ${highQualityLoaded ? "opacity-100" : "opacity-0"}
        `}
        onLoad={() => setHighQualityLoaded(true)}
      />
    </div>
  );
};
```

### Asset Preloading Strategy

```typescript
// utils/preloader.ts
class AssetPreloader {
  private preloadedAssets = new Set<string>();

  preloadImage(src: string): Promise<void> {
    if (this.preloadedAssets.has(src)) {
      return Promise.resolve();
    }

    return new Promise((resolve, reject) => {
      const img = new window.Image();
      img.onload = () => {
        this.preloadedAssets.add(src);
        resolve();
      };
      img.onerror = reject;
      img.src = src;
    });
  }

  preloadImages(srcs: string[]): Promise<void[]> {
    return Promise.all(srcs.map((src) => this.preloadImage(src)));
  }

  preloadCriticalAssets(course: Course): void {
    const criticalImages = [
      course.thumbnail,
      course.instructor.avatar,
      ...(course.lessons?.slice(0, 3).map((lesson) => lesson.thumbnail) || []),
    ].filter(Boolean);

    // Preload in background
    this.preloadImages(criticalImages).catch(console.warn);
  }
}

export const assetPreloader = new AssetPreloader();

// Hook for preloading
export const usePreloadAssets = (assets: string[]) => {
  useEffect(() => {
    if (assets.length > 0) {
      assetPreloader.preloadImages(assets).catch(console.warn);
    }
  }, [assets]);
};
```

## Network Performance

### API Response Optimization

```typescript
// services/optimizedApiClient.ts
class OptimizedApiClient {
  private requestCache = new Map<string, Promise<any>>();
  private responseCache = new Map<
    string,
    { data: any; timestamp: number; ttl: number }
  >();

  async request<T>(
    url: string,
    options: RequestInit & { cache?: { ttl: number } } = {}
  ): Promise<T> {
    const { cache, ...fetchOptions } = options;
    const cacheKey = `${url}-${JSON.stringify(fetchOptions)}`;

    // Check cache first
    if (cache) {
      const cached = this.responseCache.get(cacheKey);
      if (cached && Date.now() - cached.timestamp < cached.ttl) {
        return cached.data;
      }
    }

    // Deduplicate concurrent requests
    if (this.requestCache.has(cacheKey)) {
      return this.requestCache.get(cacheKey);
    }

    const requestPromise = this.fetchWithRetry(url, fetchOptions)
      .then((response) => response.json())
      .then((data) => {
        // Cache response if TTL specified
        if (cache) {
          this.responseCache.set(cacheKey, {
            data,
            timestamp: Date.now(),
            ttl: cache.ttl,
          });
        }
        return data;
      })
      .finally(() => {
        this.requestCache.delete(cacheKey);
      });

    this.requestCache.set(cacheKey, requestPromise);
    return requestPromise;
  }

  private async fetchWithRetry(
    url: string,
    options: RequestInit,
    maxRetries = 3
  ): Promise<Response> {
    for (let i = 0; i <= maxRetries; i++) {
      try {
        const response = await fetch(url, {
          ...options,
          headers: {
            "Accept-Encoding": "gzip, br",
            ...options.headers,
          },
        });

        if (!response.ok && response.status >= 500 && i < maxRetries) {
          throw new Error(`HTTP ${response.status}`);
        }

        return response;
      } catch (error) {
        if (i === maxRetries) throw error;

        // Exponential backoff
        await new Promise((resolve) =>
          setTimeout(resolve, Math.pow(2, i) * 1000)
        );
      }
    }

    throw new Error("Max retries exceeded");
  }
}

export const optimizedApiClient = new OptimizedApiClient();
```

### Service Worker for Caching

```typescript
// public/sw.js
const CACHE_NAME = "sphere-v1";
const STATIC_ASSETS = [
  "/",
  "/courses",
  "/dashboard",
  "/_next/static/css/",
  "/_next/static/chunks/",
];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => cache.addAll(STATIC_ASSETS))
  );
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  const url = new URL(request.url);

  // Cache static assets
  if (request.method === "GET" && url.pathname.startsWith("/_next/static/")) {
    event.respondWith(
      caches.match(request).then((response) => response || fetch(request))
    );
    return;
  }

  // Network-first for API calls
  if (url.pathname.startsWith("/api/")) {
    event.respondWith(
      fetch(request)
        .then((response) => {
          const responseClone = response.clone();
          caches
            .open(CACHE_NAME)
            .then((cache) => cache.put(request, responseClone));
          return response;
        })
        .catch(() => caches.match(request))
    );
    return;
  }

  // Cache-first for other resources
  event.respondWith(
    caches.match(request).then((response) => response || fetch(request))
  );
});
```

## Runtime Performance Monitoring

### Performance Metrics Collection

```typescript
// utils/performanceMonitor.ts
interface PerformanceMetric {
  name: string;
  value: number;
  timestamp: number;
  url: string;
  userAgent: string;
}

class PerformanceMonitor {
  private metrics: PerformanceMetric[] = [];
  private observer?: PerformanceObserver;

  init() {
    if (typeof window === "undefined") return;

    // Observe Core Web Vitals
    this.observer = new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) {
        this.recordMetric(entry.name, entry.value);
      }
    });

    this.observer.observe({
      entryTypes: ["navigation", "paint", "largest-contentful-paint"],
    });

    // Measure custom metrics
    this.measurePageLoadTime();
    this.measureRouteChangeTime();
  }

  private recordMetric(name: string, value: number) {
    const metric: PerformanceMetric = {
      name,
      value,
      timestamp: Date.now(),
      url: window.location.href,
      userAgent: navigator.userAgent,
    };

    this.metrics.push(metric);

    // Send to analytics
    this.sendMetric(metric);
  }

  private measurePageLoadTime() {
    window.addEventListener("load", () => {
      const perfData = performance.getEntriesByType(
        "navigation"
      )[0] as PerformanceNavigationTiming;

      this.recordMetric(
        "page-load-time",
        perfData.loadEventEnd - perfData.fetchStart
      );
      this.recordMetric(
        "dom-content-loaded",
        perfData.domContentLoadedEventEnd - perfData.fetchStart
      );
      this.recordMetric(
        "first-byte",
        perfData.responseStart - perfData.fetchStart
      );
    });
  }

  private measureRouteChangeTime() {
    let routeChangeStart: number;

    // Next.js route change events
    Router.events.on("routeChangeStart", () => {
      routeChangeStart = performance.now();
    });

    Router.events.on("routeChangeComplete", () => {
      if (routeChangeStart) {
        this.recordMetric(
          "route-change-time",
          performance.now() - routeChangeStart
        );
      }
    });
  }

  private async sendMetric(metric: PerformanceMetric) {
    try {
      await fetch("/api/analytics/performance", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(metric),
      });
    } catch (error) {
      console.warn("Failed to send performance metric:", error);
    }
  }

  getMetrics() {
    return [...this.metrics];
  }

  clearMetrics() {
    this.metrics = [];
  }

  destroy() {
    this.observer?.disconnect();
    Router.events.off("routeChangeStart");
    Router.events.off("routeChangeComplete");
  }
}

export const performanceMonitor = new PerformanceMonitor();
```

### Real User Monitoring (RUM)

```typescript
// hooks/useRealUserMonitoring.ts
export const useRealUserMonitoring = () => {
  useEffect(() => {
    if (typeof window === "undefined") return;

    // Measure Largest Contentful Paint
    const observer = new PerformanceObserver((list) => {
      const entries = list.getEntries();
      const lastEntry = entries[entries.length - 1];

      // Send LCP metric
      gtag("event", "lcp", {
        event_category: "Web Vitals",
        value: Math.round(lastEntry.startTime),
      });
    });

    observer.observe({ type: "largest-contentful-paint", buffered: true });

    // Measure First Input Delay
    const handleFirstInput = (event: PerformanceEventTiming) => {
      gtag("event", "fid", {
        event_category: "Web Vitals",
        value: Math.round(event.processingStart - event.startTime),
      });
    };

    // Measure Cumulative Layout Shift
    let clsValue = 0;
    const clsObserver = new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) {
        if (!(entry as any).hadRecentInput) {
          clsValue += (entry as any).value;
        }
      }
    });

    clsObserver.observe({ type: "layout-shift", buffered: true });

    // Send CLS on page unload
    const handleBeforeUnload = () => {
      gtag("event", "cls", {
        event_category: "Web Vitals",
        value: Math.round(clsValue * 1000),
      });
    };

    window.addEventListener("beforeunload", handleBeforeUnload);

    return () => {
      observer.disconnect();
      clsObserver.disconnect();
      window.removeEventListener("beforeunload", handleBeforeUnload);
    };
  }, []);
};
```

## Performance Budget and Monitoring

### Bundle Size Monitoring

```json
{
  "scripts": {
    "analyze": "ANALYZE=true npm run build",
    "lighthouse": "lighthouse http://localhost:3000 --output=json --output-path=./lighthouse-report.json",
    "performance-budget": "node scripts/check-performance-budget.js"
  }
}
```

```javascript
// scripts/check-performance-budget.js
const fs = require("fs");
const path = require("path");

const PERFORMANCE_BUDGET = {
  // Bundle sizes (in KB)
  main: 200,
  vendors: 300,
  commons: 100,

  // Performance metrics (in ms)
  "first-contentful-paint": 1500,
  "largest-contentful-paint": 2500,
  "time-to-interactive": 3500,

  // Core Web Vitals
  "cumulative-layout-shift": 0.1,
  "first-input-delay": 100,
};

function checkBundleSize() {
  const buildDir = path.join(process.cwd(), ".next/static/chunks");
  const chunks = fs.readdirSync(buildDir);

  const violations = [];

  chunks.forEach((chunk) => {
    const chunkPath = path.join(buildDir, chunk);
    const stats = fs.statSync(chunkPath);
    const sizeKB = Math.round(stats.size / 1024);

    const chunkType = chunk.includes("framework")
      ? "vendors"
      : chunk.includes("commons")
      ? "commons"
      : "main";

    const budget = PERFORMANCE_BUDGET[chunkType];

    if (budget && sizeKB > budget) {
      violations.push({
        file: chunk,
        size: sizeKB,
        budget: budget,
        overage: sizeKB - budget,
      });
    }
  });

  if (violations.length > 0) {
    console.error("❌ Performance budget violations:");
    violations.forEach((violation) => {
      console.error(
        `  ${violation.file}: ${violation.size}KB (${violation.overage}KB over budget of ${violation.budget}KB)`
      );
    });
    process.exit(1);
  }

  console.log("✅ All bundles within performance budget");
}

checkBundleSize();
```

## Best Practices Summary

### Development Guidelines

1. **Bundle Optimization**: Use code splitting and tree shaking effectively
2. **Image Optimization**: Leverage Next.js Image component and WebP format
3. **Memoization**: Use React.memo, useMemo, and useCallback strategically
4. **Virtualization**: Implement for large lists and grids
5. **Concurrent Features**: Use Suspense and transitions for better UX

### Performance Monitoring

1. **Real User Monitoring**: Track Core Web Vitals and custom metrics
2. **Bundle Analysis**: Regular bundle size monitoring and optimization
3. **Performance Budget**: Set and enforce performance budgets
4. **Lighthouse Audits**: Regular automated performance audits
5. **User Experience Metrics**: Monitor actual user experience data

### Optimization Checklist

- [ ] Implement code splitting for routes and heavy components
- [ ] Optimize images with Next.js Image component
- [ ] Add service worker for static asset caching
- [ ] Implement virtualization for large data sets
- [ ] Use React concurrent features for better UX
- [ ] Set up performance monitoring and alerting
- [ ] Configure performance budgets in CI/CD
- [ ] Optimize bundle sizes with webpack analysis
- [ ] Implement progressive loading strategies
- [ ] Monitor and optimize Core Web Vitals

---

This comprehensive performance optimization strategy ensures the Sphere E-learning platform delivers exceptional user experience with fast load times, smooth interactions, and efficient resource usage.
