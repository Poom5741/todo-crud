# Troubleshooting Guide

## Overview

This guide provides systematic approaches for diagnosing and resolving common issues in the Sphere E-learning platform, covering backend services, frontend applications, database connections, and infrastructure problems.

## Quick Diagnosis Checklist

```mermaid
graph TD
    START[Issue Reported] --> CHECK_HEALTH{Health Check}
    CHECK_HEALTH -->|Healthy| CHECK_LOGS[Check Application Logs]
    CHECK_HEALTH -->|Unhealthy| CHECK_INFRA[Check Infrastructure]

    CHECK_LOGS --> CHECK_DB{Database Connected?}
    CHECK_DB -->|No| DB_ISSUES[Database Issues]
    CHECK_DB -->|Yes| APP_ISSUES[Application Issues]

    CHECK_INFRA --> CHECK_SERVICES[Check Service Status]
    CHECK_SERVICES --> RESTART[Restart Services]

    DB_ISSUES --> RESOLVE_DB[Resolve Database]
    APP_ISSUES --> RESOLVE_APP[Resolve Application]
    RESTART --> MONITOR[Monitor Recovery]
```

## Common Issues & Solutions

### 1. Service Health Issues

#### Backend API Not Responding

**Symptoms:**

- HTTP 502/503 errors
- Connection timeouts
- Health check failures

**Diagnostic Steps:**

```bash
# Check service status
kubectl get pods -n sphere-prod
kubectl describe pod backend-api-xxx -n sphere-prod

# Check service logs
kubectl logs backend-api-xxx -n sphere-prod --tail=100

# Check health endpoint
curl -f http://localhost:8080/health
```

**Common Causes & Solutions:**

1. **Memory Exhaustion**

   ```bash
   # Check memory usage
   kubectl top pods -n sphere-prod

   # Solution: Increase memory limits
   kubectl patch deployment backend-api -p '{"spec":{"template":{"spec":{"containers":[{"name":"backend","resources":{"limits":{"memory":"1Gi"}}}]}}}}'
   ```

2. **Database Connection Issues**

   ```bash
   # Test database connectivity
   kubectl exec -it backend-api-xxx -- sh
   nc -zv postgres-host 5432

   # Check connection pool
   # Look for "connection pool exhausted" in logs
   ```

3. **High CPU Usage**

   ```bash
   # Check CPU metrics
   kubectl top pods -n sphere-prod

   # Solution: Scale horizontally
   kubectl scale deployment backend-api --replicas=5
   ```

### 2. Database Problems

#### PostgreSQL Connection Failures

**Error Messages:**

- "connection refused"
- "too many connections"
- "database does not exist"

**Diagnostic Commands:**

```bash
# Check database status
kubectl get pods -l app=postgres

# Test connection
psql $DATABASE_URL -c "SELECT version();"

# Check connection count
psql $DATABASE_URL -c "SELECT count(*) FROM pg_stat_activity;"

# Check database locks
psql $DATABASE_URL -c "SELECT * FROM pg_locks WHERE NOT granted;"
```

**Solutions:**

1. **Too Many Connections**

   ```sql
   -- Check current connections
   SELECT count(*) as connections, usename
   FROM pg_stat_activity
   GROUP BY usename;

   -- Kill idle connections
   SELECT pg_terminate_backend(pid)
   FROM pg_stat_activity
   WHERE state = 'idle'
   AND query_start < NOW() - INTERVAL '1 hour';
   ```

2. **Connection Pool Configuration**
   ```go
   // Adjust connection pool settings
   db.SetMaxOpenConns(25)     // Reduce max connections
   db.SetMaxIdleConns(5)      // Reduce idle connections
   db.SetConnMaxLifetime(5 * time.Minute)
   ```

#### MongoDB Connection Issues

**Diagnostic Steps:**

```bash
# Test MongoDB connection
mongo $MONGODB_URL --eval "db.adminCommand('ismaster')"

# Check MongoDB status
kubectl exec -it mongodb-pod -- mongo --eval "rs.status()"

# Monitor MongoDB metrics
kubectl exec -it mongodb-pod -- mongo --eval "db.serverStatus()"
```

**Common Solutions:**

```javascript
// Check collection indexes
db.courses.getIndexes();

// Rebuild problematic indexes
db.courses.reIndex();

// Check slow queries
db.setProfilingLevel(2, { slowms: 100 });
db.system.profile.find().sort({ ts: -1 }).limit(5);
```

### 3. Authentication & Authorization Issues

#### JWT Token Problems

**Error Messages:**

- "invalid token"
- "token expired"
- "unauthorized access"

**Diagnostic Steps:**

```bash
# Decode JWT token (without verification)
echo "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." | base64 -d

# Check token expiration
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users/me

# Verify JWT secret configuration
kubectl get secret jwt-secrets -o yaml
```

**Solutions:**

1. **Clock Skew Issues**

   ```go
   // Add clock skew tolerance
   token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
       return []byte(jwtSecret), nil
   }, jwt.WithLeeway(5*time.Second))
   ```

2. **Token Refresh Problems**
   ```typescript
   // Implement proper token refresh
   const refreshToken = async () => {
     try {
       const response = await api.post("/auth/refresh", {
         refresh_token: getRefreshToken(),
       });
       setAccessToken(response.data.access_token);
     } catch (error) {
       // Redirect to login
       window.location.href = "/login";
     }
   };
   ```

### 4. Frontend Application Issues

#### React Application Not Loading

**Symptoms:**

- Blank white screen
- JavaScript errors in console
- Build failures

**Diagnostic Steps:**

```bash
# Check frontend build
cd front && npm run build

# Check for JavaScript errors
# Open browser console and look for errors

# Check network requests
# Use browser dev tools Network tab

# Verify environment variables
echo $NEXT_PUBLIC_API_URL
```

**Common Solutions:**

1. **Build Issues**

   ```bash
   # Clear build cache
   rm -rf .next node_modules package-lock.json
   npm install
   npm run build
   ```

2. **API Connection Problems**

   ```typescript
   // Check API configuration
   const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

   // Test API connectivity
   fetch(`${API_URL}/health`)
     .then((response) => console.log("API Status:", response.status))
     .catch((error) => console.error("API Error:", error));
   ```

3. **Memory Issues**
   ```bash
   # Increase Node.js memory limit
   export NODE_OPTIONS="--max-old-space-size=4096"
   npm run build
   ```

### 5. Performance Issues

#### Slow API Response Times

**Diagnostic Tools:**

```bash
# Monitor API response times
curl -w "@curl-format.txt" -o /dev/null -s http://localhost:8080/api/v1/courses

# Check database query performance
EXPLAIN ANALYZE SELECT * FROM courses WHERE category = 'programming';

# Monitor system resources
top -p $(pgrep -f "backend-api")
```

**Optimization Strategies:**

1. **Database Query Optimization**

   ```sql
   -- Add missing indexes
   CREATE INDEX idx_courses_category ON courses(category);
   CREATE INDEX idx_enrollments_user_course ON enrollments(user_id, course_id);

   -- Analyze slow queries
   SELECT query, mean_time, calls
   FROM pg_stat_statements
   ORDER BY mean_time DESC LIMIT 10;
   ```

2. **Caching Implementation**
   ```go
   // Add Redis caching
   func (s *CourseService) GetPopularCourses(ctx context.Context) ([]*Course, error) {
       cacheKey := "popular_courses"

       // Try cache first
       if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
           var courses []*Course
           json.Unmarshal([]byte(cached), &courses)
           return courses, nil
       }

       // Fallback to database
       courses, err := s.storage.GetPopularCourses(ctx)
       if err != nil {
           return nil, err
       }

       // Cache the result
       coursesJSON, _ := json.Marshal(courses)
       s.redis.Set(ctx, cacheKey, coursesJSON, 5*time.Minute)

       return courses, nil
   }
   ```

### 6. Infrastructure Issues

#### Kubernetes Pod Issues

**Pod Not Starting:**

```bash
# Check pod events
kubectl describe pod backend-api-xxx

# Check resource constraints
kubectl get nodes
kubectl describe node node-name

# Check image pull issues
kubectl get events --sort-by=.metadata.creationTimestamp
```

**Pod Crashing:**

```bash
# Check pod logs
kubectl logs backend-api-xxx --previous

# Check resource limits
kubectl get pod backend-api-xxx -o yaml | grep -A 10 resources

# Check liveness/readiness probes
kubectl describe pod backend-api-xxx | grep -A 10 Liveness
```

#### Load Balancer Issues

**Service Not Accessible:**

```bash
# Check service configuration
kubectl get svc backend-service -o yaml

# Check endpoints
kubectl get endpoints backend-service

# Test internal connectivity
kubectl run debug --image=busybox -it --rm -- sh
# Inside the pod:
wget -qO- http://backend-service/health
```

### 7. Monitoring & Alerts

#### Setting Up Monitoring

```yaml
# monitoring/alerts.yaml
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: sphere-alerts
spec:
  groups:
    - name: sphere.rules
      rules:
        - alert: HighErrorRate
          expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.1
          for: 5m
          annotations:
            summary: "High error rate detected"
            description: "Error rate is {{ $value }} errors per second"

        - alert: DatabaseConnectionFailure
          expr: up{job="postgres"} == 0
          for: 1m
          annotations:
            summary: "Database connection failed"
            description: "PostgreSQL database is not responding"
```

#### Log Analysis Commands

```bash
# Search for specific errors
kubectl logs -l app=backend-api | grep "ERROR" | tail -20

# Monitor real-time logs
kubectl logs -f deployment/backend-api

# Search across multiple pods
kubectl logs -l app=backend-api --all-containers=true | grep "database connection failed"

# Export logs for analysis
kubectl logs deployment/backend-api --since=1h > backend-logs.txt
```

## Debugging Tools & Scripts

### Health Check Script

```bash
#!/bin/bash
# scripts/health-check.sh

echo "🏥 Sphere E-learning Health Check"
echo "=================================="

# 1. Check service endpoints
echo "Checking service endpoints..."
services=("http://localhost:8080/health" "http://localhost:8090/health" "http://localhost:3000")

for service in "${services[@]}"; do
    if curl -sf "$service" > /dev/null; then
        echo "✅ $service - OK"
    else
        echo "❌ $service - FAILED"
    fi
done

# 2. Check database connections
echo -e "\nChecking database connections..."
if psql $DATABASE_URL -c "SELECT 1" > /dev/null 2>&1; then
    echo "✅ PostgreSQL - Connected"
else
    echo "❌ PostgreSQL - Connection Failed"
fi

if mongo $MONGODB_URL --eval "db.adminCommand('ping')" > /dev/null 2>&1; then
    echo "✅ MongoDB - Connected"
else
    echo "❌ MongoDB - Connection Failed"
fi

if redis-cli -u $REDIS_URL ping > /dev/null 2>&1; then
    echo "✅ Redis - Connected"
else
    echo "❌ Redis - Connection Failed"
fi

# 3. Check disk space
echo -e "\nChecking disk space..."
df -h | grep -E "(/$|/var)" | while read line; do
    usage=$(echo $line | awk '{print $5}' | sed 's/%//')
    if [ $usage -gt 85 ]; then
        echo "⚠️  High disk usage: $line"
    else
        echo "✅ Disk usage OK: $line"
    fi
done

echo -e "\nHealth check completed!"
```

### Performance Monitoring Script

```bash
#!/bin/bash
# scripts/performance-monitor.sh

echo "📊 Performance Monitor"
echo "====================="

# Monitor API response times
echo "API Response Times:"
for endpoint in "/health" "/api/v1/courses" "/api/v1/users/me"; do
    response_time=$(curl -w "%{time_total}" -o /dev/null -s http://localhost:8080$endpoint)
    echo "$endpoint: ${response_time}s"
done

# Monitor system resources
echo -e "\nSystem Resources:"
echo "CPU Usage: $(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | awk -F'%' '{print $1}')"
echo "Memory Usage: $(free | grep Mem | awk '{printf "%.2f%%", $3/$2 * 100.0}')"
echo "Disk Usage: $(df / | tail -1 | awk '{print $5}')"

# Monitor database connections
echo -e "\nDatabase Connections:"
psql $DATABASE_URL -c "SELECT count(*) as active_connections FROM pg_stat_activity WHERE state = 'active';" -t
```

## Emergency Procedures

### Service Recovery

```bash
#!/bin/bash
# scripts/emergency-recovery.sh

echo "🚨 Emergency Recovery Procedure"
echo "==============================="

# 1. Scale down problematic services
kubectl scale deployment backend-api --replicas=0
sleep 10

# 2. Clear cache to reset state
redis-cli -u $REDIS_URL FLUSHALL

# 3. Restart database connections
kubectl rollout restart deployment/backend-api

# 4. Scale back up gradually
kubectl scale deployment backend-api --replicas=1
sleep 30
kubectl scale deployment backend-api --replicas=3

# 5. Verify recovery
kubectl get pods -l app=backend-api
curl http://localhost:8080/health
```

### Rollback Procedure

```bash
#!/bin/bash
# scripts/rollback.sh

PREVIOUS_VERSION=${1:-"previous"}

echo "🔄 Rolling back to version: $PREVIOUS_VERSION"

# Rollback backend
kubectl rollout undo deployment/backend-api
kubectl rollout status deployment/backend-api

# Rollback frontend
kubectl rollout undo deployment/frontend-app
kubectl rollout status deployment/frontend-app

# Verify rollback
kubectl get pods
curl http://localhost:8080/health
```

## Prevention Best Practices

### Monitoring Setup

1. **Application Metrics**: CPU, memory, response times
2. **Database Monitoring**: Connection pool, query performance
3. **Infrastructure Monitoring**: Node health, network connectivity
4. **Log Aggregation**: Centralized logging with search capabilities
5. **Alerting**: Proactive notifications for critical issues

### Regular Maintenance

1. **Weekly Health Checks**: Run comprehensive system checks
2. **Monthly Security Updates**: Update dependencies and OS patches
3. **Quarterly Load Testing**: Verify system performance under load
4. **Database Maintenance**: Index optimization, statistics updates

### Documentation Updates

1. **Keep runbooks current** with system changes
2. **Document new issues** and their solutions
3. **Review and update** monitoring thresholds
4. **Train team members** on troubleshooting procedures

---

This troubleshooting guide provides systematic approaches for quickly identifying and resolving issues to maintain system reliability and performance.
