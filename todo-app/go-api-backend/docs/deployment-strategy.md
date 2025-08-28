# Deployment Strategy Implementation

## Overview
This document outlines a comprehensive deployment strategy for the Go-based API backend, including containerization, CI/CD pipeline configuration, blue-green deployment implementation, and rollback procedures.

## Containerization Strategy

### Multi-Stage Dockerfile

```dockerfile
# Dockerfile
# Build stage
FROM golang:1.20-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Final stage
FROM alpine:3.18

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/main .

# Copy configuration files
COPY --from=builder /app/configs ./configs
COPY --from=builder /app/migrations ./migrations

# Change ownership to non-root user
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./main"]
```

### Docker Compose for Development

```yaml
# docker-compose.yml
version: '3.8'

services:
  api:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - ENV=development
      - DATABASE_URL=postgres://todouser:todopass@postgres:5432/tododb?sslmode=disable
      - REDIS_URL=redis://redis:6379/0
      - JWT_SECRET=dev-secret-key
      - LOG_LEVEL=debug
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    volumes:
      - ./logs:/app/logs
    networks:
      - todo-network
    restart: unless-stopped

  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: tododb
      POSTGRES_USER: todouser
      POSTGRES_PASSWORD: todopass
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U todouser -d tododb"]
      interval: 10s
      timeout: 5s
      retries: 5
    networks:
      - todo-network
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5
    networks:
      - todo-network
    restart: unless-stopped

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf
      - ./nginx/ssl:/etc/nginx/ssl
    depends_on:
      - api
    networks:
      - todo-network
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:

networks:
  todo-network:
    driver: bridge
```

### Production Docker Compose

```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  api:
    image: todo-api:${VERSION:-latest}
    deploy:
      replicas: 3
      restart_policy:
        condition: on-failure
        delay: 5s
        max_attempts: 3
      resources:
        limits:
          cpus: '0.5'
          memory: 512M
        reservations:
          cpus: '0.25'
          memory: 256M
    environment:
      - ENV=production
      - DATABASE_URL=${DATABASE_URL}
      - REDIS_URL=${REDIS_URL}
      - JWT_SECRET=${JWT_SECRET}
      - LOG_LEVEL=info
    secrets:
      - db_password
      - jwt_secret
    networks:
      - todo-network
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.prod.conf:/etc/nginx/nginx.conf
      - ./nginx/ssl:/etc/nginx/ssl
    depends_on:
      - api
    networks:
      - todo-network
    deploy:
      replicas: 2
      restart_policy:
        condition: on-failure

secrets:
  db_password:
    external: true
  jwt_secret:
    external: true

networks:
  todo-network:
    external: true
```

## CI/CD Pipeline Configuration

### GitHub Actions Workflow

```yaml
# .github/workflows/deploy.yml
name: Deploy

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: testpass
          POSTGRES_USER: testuser
          POSTGRES_DB: testdb
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432
      
      redis:
        image: redis:7-alpine
        options: >-
          --health-cmd "redis-cli ping"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 6379:6379
    
    steps:
    - name: Checkout code
      uses: actions/checkout@v4
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.20'
    
    - name: Cache Go modules
      uses: actions/cache@v3
      with:
        path: ~/go/pkg/mod
        key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
        restore-keys: |
          ${{ runner.os }}-go-
    
    - name: Install dependencies
      run: go mod download
    
    - name: Run tests
      run: |
        make test
        make test-integration
      env:
        TEST_DATABASE_URL: postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable
        TEST_REDIS_URL: redis://localhost:6379/1
    
    - name: Upload coverage reports
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out

  security-scan:
    runs-on: ubuntu-latest
    needs: test
    
    steps:
    - name: Checkout code
      uses: actions/checkout@v4
    
    - name: Run Trivy vulnerability scanner
      uses: aquasecurity/trivy-action@master
      with:
        scan-type: 'fs'
        scan-ref: '.'
        format: 'sarif'
        output: 'trivy-results.sarif'
    
    - name: Upload Trivy scan results
      uses: github/codeql-action/upload-sarif@v2
      with:
        sarif_file: 'trivy-results.sarif'

  build:
    runs-on: ubuntu-latest
    needs: [test, security-scan]
    if: github.event_name == 'push'
    
    outputs:
      image-digest: ${{ steps.build.outputs.digest }}
      image-tag: ${{ steps.meta.outputs.tags }}
    
    steps:
    - name: Checkout code
      uses: actions/checkout@v4
    
    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v3
    
    - name: Log in to Container Registry
      uses: docker/login-action@v3
      with:
        registry: ${{ env.REGISTRY }}
        username: ${{ github.actor }}
        password: ${{ secrets.GITHUB_TOKEN }}
    
    - name: Extract metadata
      id: meta
      uses: docker/metadata-action@v5
      with:
        images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
        tags: |
          type=ref,event=branch
          type=ref,event=pr
          type=sha,prefix={{branch}}-
          type=raw,value=latest,enable={{is_default_branch}}
    
    - name: Build and push Docker image
      id: build
      uses: docker/build-push-action@v5
      with:
        context: .
        push: true
        tags: ${{ steps.meta.outputs.tags }}
        labels: ${{ steps.meta.outputs.labels }}
        cache-from: type=gha
        cache-to: type=gha,mode=max
        platforms: linux/amd64,linux/arm64

  deploy-staging:
    runs-on: ubuntu-latest
    needs: build
    if: github.ref == 'refs/heads/develop'
    environment: staging
    
    steps:
    - name: Checkout code
      uses: actions/checkout@v4
    
    - name: Deploy to staging
      run: |
        echo "Deploying to staging environment"
        # Add staging deployment commands here
        ./scripts/deploy.sh staging ${{ needs.build.outputs.image-tag }}
      env:
        KUBECONFIG: ${{ secrets.STAGING_KUBECONFIG }}
        IMAGE_TAG: ${{ needs.build.outputs.image-tag }}

  deploy-production:
    runs-on: ubuntu-latest
    needs: build
    if: github.ref == 'refs/heads/main'
    environment: production
    
    steps:
    - name: Checkout code
      uses: actions/checkout@v4
    
    - name: Deploy to production
      run: |
        echo "Deploying to production environment"
        ./scripts/deploy.sh production ${{ needs.build.outputs.image-tag }}
      env:
        KUBECONFIG: ${{ secrets.PRODUCTION_KUBECONFIG }}
        IMAGE_TAG: ${{ needs.build.outputs.image-tag }}

  notify:
    runs-on: ubuntu-latest
    needs: [deploy-staging, deploy-production]
    if: always()
    
    steps:
    - name: Notify deployment status
      uses: 8398a7/action-slack@v3
      with:
        status: ${{ job.status }}
        channel: '#deployments'
        webhook_url: ${{ secrets.SLACK_WEBHOOK }}
```

### Deployment Scripts

#### Main Deployment Script

```bash
#!/bin/bash
# scripts/deploy.sh

set -e

ENVIRONMENT=$1
IMAGE_TAG=$2

if [ -z "$ENVIRONMENT" ] || [ -z "$IMAGE_TAG" ]; then
    echo "Usage: $0 <environment> <image_tag>"
    exit 1
fi

echo "Deploying to $ENVIRONMENT with image tag: $IMAGE_TAG"

# Set environment-specific variables
case $ENVIRONMENT in
    "staging")
        NAMESPACE="todo-staging"
        REPLICAS=2
        RESOURCES_LIMITS_CPU="500m"
        RESOURCES_LIMITS_MEMORY="512Mi"
        RESOURCES_REQUESTS_CPU="250m"
        RESOURCES_REQUESTS_MEMORY="256Mi"
        ;;
    "production")
        NAMESPACE="todo-production"
        REPLICAS=3
        RESOURCES_LIMITS_CPU="1000m"
        RESOURCES_LIMITS_MEMORY="1Gi"
        RESOURCES_REQUESTS_CPU="500m"
        RESOURCES_REQUESTS_MEMORY="512Mi"
        ;;
    *)
        echo "Unknown environment: $ENVIRONMENT"
        exit 1
        ;;
esac

# Create namespace if it doesn't exist
kubectl create namespace $NAMESPACE --dry-run=client -o yaml | kubectl apply -f -

# Apply secrets
kubectl apply -f k8s/secrets/$ENVIRONMENT/ -n $NAMESPACE

# Apply configmaps
kubectl apply -f k8s/configmaps/$ENVIRONMENT/ -n $NAMESPACE

# Update deployment with new image
envsubst < k8s/deployment.yaml | kubectl apply -f - -n $NAMESPACE

# Apply services
kubectl apply -f k8s/service.yaml -n $NAMESPACE

# Apply ingress
kubectl apply -f k8s/ingress/$ENVIRONMENT/ -n $NAMESPACE

# Wait for rollout to complete
kubectl rollout status deployment/todo-api -n $NAMESPACE --timeout=300s

# Run health check
./scripts/health-check.sh $ENVIRONMENT

echo "Deployment to $ENVIRONMENT completed successfully!"
```

#### Health Check Script

```bash
#!/bin/bash
# scripts/health-check.sh

set -e

ENVIRONMENT=$1

case $ENVIRONMENT in
    "staging")
        HEALTH_URL="https://api-staging.todo.com/health"
        ;;
    "production")
        HEALTH_URL="https://api.todo.com/health"
        ;;
    *)
        echo "Unknown environment: $ENVIRONMENT"
        exit 1
        ;;
esac

echo "Running health check for $ENVIRONMENT..."

# Wait for service to be ready
for i in {1..30}; do
    if curl -f -s $HEALTH_URL > /dev/null; then
        echo "Health check passed!"
        exit 0
    fi
    echo "Attempt $i: Health check failed, retrying in 10 seconds..."
    sleep 10
done

echo "Health check failed after 30 attempts"
exit 1
```

## Kubernetes Deployment Configuration

### Deployment Manifest

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: todo-api
  labels:
    app: todo-api
    version: ${IMAGE_TAG}
spec:
  replicas: ${REPLICAS}
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: todo-api
  template:
    metadata:
      labels:
        app: todo-api
        version: ${IMAGE_TAG}
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      serviceAccountName: todo-api
      securityContext:
        runAsNonRoot: true
        runAsUser: 1001
        fsGroup: 1001
      containers:
      - name: todo-api
        image: ghcr.io/your-org/todo-api:${IMAGE_TAG}
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: ENV
          value: ${ENVIRONMENT}
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: todo-secrets
              key: database-url
        - name: REDIS_URL
          valueFrom:
            secretKeyRef:
              name: todo-secrets
              key: redis-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: todo-secrets
              key: jwt-secret
        resources:
          limits:
            cpu: ${RESOURCES_LIMITS_CPU}
            memory: ${RESOURCES_LIMITS_MEMORY}
          requests:
            cpu: ${RESOURCES_REQUESTS_CPU}
            memory: ${RESOURCES_REQUESTS_MEMORY}
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3
        volumeMounts:
        - name: config
          mountPath: /app/configs
          readOnly: true
        - name: logs
          mountPath: /app/logs
      volumes:
      - name: config
        configMap:
          name: todo-config
      - name: logs
        emptyDir: {}
      imagePullSecrets:
      - name: ghcr-secret
```

### Service Configuration

```yaml
# k8s/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: todo-api-service
  labels:
    app: todo-api
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 8080
    protocol: TCP
    name: http
  selector:
    app: todo-api
---
apiVersion: v1
kind: Service
metadata:
  name: todo-api-headless
  labels:
    app: todo-api
spec:
  type: ClusterIP
  clusterIP: None
  ports:
  - port: 80
    targetPort: 8080
    protocol: TCP
    name: http
  selector:
    app: todo-api
```

### Ingress Configuration

```yaml
# k8s/ingress/production/ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: todo-api-ingress
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
spec:
  tls:
  - hosts:
    - api.todo.com
    secretName: todo-api-tls
  rules:
  - host: api.todo.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: todo-api-service
            port:
              number: 80
```

## Blue-Green Deployment Strategy

### Blue-Green Deployment Script

```bash
#!/bin/bash
# scripts/blue-green-deploy.sh

set -e

ENVIRONMENT=$1
IMAGE_TAG=$2
NAMESPACE="todo-$ENVIRONMENT"

if [ -z "$ENVIRONMENT" ] || [ -z "$IMAGE_TAG" ]; then
    echo "Usage: $0 <environment> <image_tag>"
    exit 1
fi

echo "Starting blue-green deployment to $ENVIRONMENT with image: $IMAGE_TAG"

# Determine current and new colors
CURRENT_COLOR=$(kubectl get service todo-api-service -n $NAMESPACE -o jsonpath='{.spec.selector.color}' 2>/dev/null || echo "blue")

if [ "$CURRENT_COLOR" = "blue" ]; then
    NEW_COLOR="green"
else
    NEW_COLOR="blue"
fi

echo "Current color: $CURRENT_COLOR"
echo "New color: $NEW_COLOR"

# Deploy new version with new color
echo "Deploying new version with color: $NEW_COLOR"
envsubst < k8s/deployment-$NEW_COLOR.yaml | \
    sed "s/{{IMAGE_TAG}}/$IMAGE_TAG/g" | \
    sed "s/{{COLOR}}/$NEW_COLOR/g" | \
    kubectl apply -f - -n $NAMESPACE

# Wait for new deployment to be ready
echo "Waiting for new deployment to be ready..."
kubectl rollout status deployment/todo-api-$NEW_COLOR -n $NAMESPACE --timeout=300s

# Run health checks on new deployment
echo "Running health checks on new deployment..."
NEW_POD=$(kubectl get pods -n $NAMESPACE -l app=todo-api,color=$NEW_COLOR -o jsonpath='{.items[0].metadata.name}')
kubectl port-forward -n $NAMESPACE $NEW_POD 8081:8080 &
PORT_FORWARD_PID=$!

sleep 5

# Health check
if curl -f -s http://localhost:8081/health > /dev/null; then
    echo "Health check passed for new deployment"
else
    echo "Health check failed for new deployment"
    kill $PORT_FORWARD_PID
    exit 1
fi

kill $PORT_FORWARD_PID

# Switch traffic to new deployment
echo "Switching traffic to new deployment..."
kubectl patch service todo-api-service -n $NAMESPACE -p '{"spec":{"selector":{"color":"'$NEW_COLOR'"}}}'

# Wait a bit for traffic to switch
sleep 10

# Run final health check
echo "Running final health check..."
./scripts/health-check.sh $ENVIRONMENT

# Scale down old deployment
echo "Scaling down old deployment..."
kubectl scale deployment todo-api-$CURRENT_COLOR -n $NAMESPACE --replicas=0

echo "Blue-green deployment completed successfully!"
echo "Active color is now: $NEW_COLOR"
```

### Blue-Green Deployment Manifests

```yaml
# k8s/deployment-blue.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: todo-api-blue
  labels:
    app: todo-api
    color: blue
spec:
  replicas: ${REPLICAS}
  selector:
    matchLabels:
      app: todo-api
      color: blue
  template:
    metadata:
      labels:
        app: todo-api
        color: blue
    spec:
      # ... same as regular deployment but with color: blue label
```

```yaml
# k8s/deployment-green.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: todo-api-green
  labels:
    app: todo-api
    color: green
spec:
  replicas: ${REPLICAS}
  selector:
    matchLabels:
      app: todo-api
      color: green
  template:
    metadata:
      labels:
        app: todo-api
        color: green
    spec:
      # ... same as regular deployment but with color: green label
```

## Rollback Procedures

### Automatic Rollback Script

```bash
#!/bin/bash
# scripts/rollback.sh

set -e

ENVIRONMENT=$1
NAMESPACE="todo-$ENVIRONMENT"

if [ -z "$ENVIRONMENT" ]; then
    echo "Usage: $0 <environment>"
    exit 1
fi

echo "Starting rollback for $ENVIRONMENT..."

# Get current deployment
CURRENT_DEPLOYMENT=$(kubectl get deployment -n $NAMESPACE -l app=todo-api --sort-by=.metadata.creationTimestamp -o jsonpath='{.items[-1].metadata.name}')

echo "Current deployment: $CURRENT_DEPLOYMENT"

# Rollback to previous revision
echo "Rolling back to previous revision..."
kubectl rollout undo deployment/$CURRENT_DEPLOYMENT -n $NAMESPACE

# Wait for rollback to complete
echo "Waiting for rollback to complete..."
kubectl rollout status deployment/$CURRENT_DEPLOYMENT -n $NAMESPACE --timeout=300s

# Run health check
echo "Running health check after rollback..."
./scripts/health-check.sh $ENVIRONMENT

echo "Rollback completed successfully!"

# Get rollback details
REVISION=$(kubectl rollout history deployment/$CURRENT_DEPLOYMENT -n $NAMESPACE --revision=0 | tail -1 | awk '{print $1}')
echo "Rolled back to revision: $REVISION"
```

### Emergency Rollback for Blue-Green

```bash
#!/bin/bash
# scripts/emergency-rollback.sh

set -e

ENVIRONMENT=$1
NAMESPACE="todo-$ENVIRONMENT"

if [ -z "$ENVIRONMENT" ]; then
    echo "Usage: $0 <environment>"
    exit 1
fi

echo "Starting emergency rollback for $ENVIRONMENT..."

# Get current active color
CURRENT_COLOR=$(kubectl get service todo-api-service -n $NAMESPACE -o jsonpath='{.spec.selector.color}')

if [ "$CURRENT_COLOR" = "blue" ]; then
    PREVIOUS_COLOR="green"
else
    PREVIOUS_COLOR="blue"
fi

echo "Current active color: $CURRENT_COLOR"
echo "Rolling back to color: $PREVIOUS_COLOR"

# Check if previous deployment exists and is ready
PREVIOUS_REPLICAS=$(kubectl get deployment todo-api-$PREVIOUS_COLOR -n $NAMESPACE -o jsonpath='{.spec.replicas}' 2>/dev/null || echo "0")

if [ "$PREVIOUS_REPLICAS" = "0" ]; then
    echo "Previous deployment is scaled down. Scaling up..."
    kubectl scale deployment todo-api-$PREVIOUS_COLOR -n $NAMESPACE --replicas=3
    kubectl rollout status deployment/todo-api-$PREVIOUS_COLOR -n $NAMESPACE --timeout=300s
fi

# Switch traffic back to previous deployment
echo "Switching traffic back to previous deployment..."
kubectl patch service todo-api-service -n $NAMESPACE -p '{"spec":{"selector":{"color":"'$PREVIOUS_COLOR'"}}}'

# Wait for traffic to switch
sleep 10

# Run health check
echo "Running health check after emergency rollback..."
./scripts/health-check.sh $ENVIRONMENT

echo "Emergency rollback completed successfully!"
echo "Active color is now: $PREVIOUS_COLOR"
```

## Monitoring and Alerting

### Deployment Monitoring

```yaml
# k8s/monitoring/servicemonitor.yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: todo-api-metrics
  labels:
    app: todo-api
spec:
  selector:
    matchLabels:
      app: todo-api
  endpoints:
  - port: http
    path: /metrics
    interval: 30s
    scrapeTimeout: 10s
```

### Deployment Alerts

```yaml
# k8s/monitoring/alerts.yaml
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: todo-api-deployment-alerts
spec:
  groups:
  - name: deployment
    rules:
    - alert: DeploymentReplicasMismatch
      expr: kube_deployment_spec_replicas != kube_deployment_status_ready_replicas
      for: 5m
      labels:
        severity: warning
      annotations:
        summary: "Deployment has mismatched replicas"
        description: "Deployment {{ $labels.deployment }} in namespace {{ $labels.namespace }} has {{ $value }} ready replicas, expected {{ $labels.spec_replicas }}"
    
    - alert: DeploymentRolloutStuck
      expr: kube_deployment_status_condition{condition="Progressing",status="false"} == 1
      for: 10m
      labels:
        severity: critical
      annotations:
        summary: "Deployment rollout is stuck"
        description: "Deployment {{ $labels.deployment }} in namespace {{ $labels.namespace }} rollout is stuck"
    
    - alert: PodCrashLooping
      expr: rate(kube_pod_container_status_restarts_total[15m]) > 0
      for: 5m
      labels:
        severity: warning
      annotations:
        summary: "Pod is crash looping"
        description: "Pod {{ $labels.pod }} in namespace {{ $labels.namespace }} is crash looping"
```

## Implementation Timeline

### Phase 1: Containerization (Week 1)
- [ ] Create multi-stage Dockerfile
- [ ] Set up Docker Compose for development
- [ ] Configure production Docker Compose
- [ ] Test container builds and deployments

### Phase 2: CI/CD Pipeline (Week 2)
- [ ] Set up GitHub Actions workflows
- [ ] Configure automated testing in CI
- [ ] Implement security scanning
- [ ] Set up container registry

### Phase 3: Kubernetes Deployment (Week 3)
- [ ] Create Kubernetes manifests
- [ ] Set up deployment scripts
- [ ] Configure ingress and services
- [ ] Implement health checks

### Phase 4: Blue-Green Deployment (Week 4)
- [ ] Implement blue-green deployment strategy
- [ ] Create rollback procedures
- [ ] Set up monitoring and alerting
- [ ] Test deployment scenarios

### Phase 5: Production Readiness (Week 5)
- [ ] Security hardening
- [ ] Performance optimization
- [ ] Documentation completion
- [ ] Team training and handover

This comprehensive deployment strategy ensures reliable, scalable, and maintainable deployments of the Go API backend with proper CI/CD automation, blue-green deployment capabilities, and robust rollback procedures.