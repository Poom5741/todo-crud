# Deployment Architecture

## Overview

The Sphere E-learning platform uses a cloud-native deployment architecture on Microsoft Azure with Kubernetes orchestration, Infrastructure as Code (Terraform), and comprehensive CI/CD pipelines for reliable, scalable deployments.

## Infrastructure Overview

```mermaid
graph TB
    subgraph "Azure Cloud"
        subgraph "AKS Cluster"
            FE_POD[Frontend Pods]
            FO_POD[Frontoffice Pods]
            BE_POD[Backend Pods]
            BO_POD[Backoffice Pods]
        end

        subgraph "Data Services"
            PG[Azure PostgreSQL]
            MONGO[Azure CosmosDB]
            REDIS[Azure Cache Redis]
        end

        subgraph "Support Services"
            LB[Load Balancer]
            DNS[Azure DNS]
            CDN[Azure CDN]
            VAULT[Key Vault]
        end
    end

    subgraph "External"
        USERS[Users]
        ADMINS[Administrators]
    end

    USERS --> LB
    ADMINS --> LB
    LB --> FE_POD
    LB --> FO_POD
    FE_POD --> BE_POD
    FO_POD --> BO_POD
    BE_POD --> PG
    BE_POD --> MONGO
    BE_POD --> REDIS
    BO_POD --> PG
    CDN --> FE_POD
```

## Kubernetes Configuration

### Namespace Structure

```yaml
# namespaces/environments.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: sphere-dev
---
apiVersion: v1
kind: Namespace
metadata:
  name: sphere-staging
---
apiVersion: v1
kind: Namespace
metadata:
  name: sphere-prod
```

### Backend Deployment

```yaml
# deployments/backend.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: backend-api
  namespace: sphere-prod
spec:
  replicas: 3
  selector:
    matchLabels:
      app: backend-api
  template:
    metadata:
      labels:
        app: backend-api
    spec:
      containers:
      - name: backend
        image: sphereregistry.azurecr.io/backend:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: database-secrets
              key: postgres-url
        - name: REDIS_URL
          valueFrom:
            secretKeyRef:
              name: cache-secrets
              key: redis-url
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: backend-service
  namespace: sphere-prod
spec:
  selector:
    app: backend-api
  ports:
  - port: 80
    targetPort: 8080
  type: ClusterIP
```

### Frontend Deployment

```yaml
# deployments/frontend.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: frontend-app
  namespace: sphere-prod
spec:
  replicas: 2
  selector:
    matchLabels:
      app: frontend-app
  template:
    metadata:
      labels:
        app: frontend-app
    spec:
      containers:
      - name: frontend
        image: sphereregistry.azurecr.io/frontend:latest
        ports:
        - containerPort: 3000
        env:
        - name: NEXT_PUBLIC_API_URL
          value: "https://api.sphere-elearning.com"
        - name: NEXT_PUBLIC_ENVIRONMENT
          value: "production"
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
```

## Terraform Infrastructure

### Main Infrastructure

```hcl
# main.tf
terraform {
  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~>3.0"
    }
  }
  backend "azurerm" {
    resource_group_name  = "tfstate"
    storage_account_name = "spheretfstate"
    container_name      = "tfstate"
    key                = "prod.terraform.tfstate"
  }
}

provider "azurerm" {
  features {}
}

# Resource Group
resource "azurerm_resource_group" "main" {
  name     = var.resource_group_name
  location = var.location
}

# AKS Cluster
resource "azurerm_kubernetes_cluster" "main" {
  name                = var.cluster_name
  location            = azurerm_resource_group.main.location
  resource_group_name = azurerm_resource_group.main.name
  dns_prefix          = "${var.cluster_name}-dns"

  default_node_pool {
    name       = "default"
    node_count = var.node_count
    vm_size    = var.vm_size
  }

  identity {
    type = "SystemAssigned"
  }

  tags = var.tags
}

# PostgreSQL Database
resource "azurerm_postgresql_flexible_server" "main" {
  name                   = var.postgres_server_name
  resource_group_name    = azurerm_resource_group.main.name
  location               = azurerm_resource_group.main.location
  version                = "14"
  administrator_login    = var.postgres_admin_username
  administrator_password = var.postgres_admin_password

  storage_mb = 32768
  sku_name   = "GP_Standard_D2s_v3"

  backup_retention_days = 35
  geo_redundant_backup_enabled = true
}

# Redis Cache
resource "azurerm_redis_cache" "main" {
  name                = var.redis_name
  location            = azurerm_resource_group.main.location
  resource_group_name = azurerm_resource_group.main.name
  capacity            = 1
  family              = "C"
  sku_name            = "Standard"

  redis_configuration {
    maxmemory_reserved = 30
    maxmemory_delta    = 30
    maxmemory_policy   = "allkeys-lru"
  }
}
```

### Database Configuration

```hcl
# database.tf
resource "azurerm_cosmosdb_account" "main" {
  name                = var.cosmosdb_name
  location            = azurerm_resource_group.main.location
  resource_group_name = azurerm_resource_group.main.name
  offer_type          = "Standard"
  kind                = "MongoDB"

  consistency_policy {
    consistency_level = "Session"
  }

  geo_location {
    location          = azurerm_resource_group.main.location
    failover_priority = 0
  }
}

resource "azurerm_cosmosdb_mongo_database" "main" {
  name                = var.mongodb_database_name
  resource_group_name = azurerm_cosmosdb_account.main.resource_group_name
  account_name        = azurerm_cosmosdb_account.main.name
  throughput          = 400
}
```

## CI/CD Pipeline

### GitLab CI Configuration

```yaml
# .gitlab-ci.yml
stages:
  - test
  - build
  - deploy-dev
  - deploy-staging
  - deploy-prod

variables:
  REGISTRY: sphereregistry.azurecr.io
  IMAGE_TAG: $CI_COMMIT_SHORT_SHA

# Testing Stage
test-backend:
  stage: test
  image: golang:1.20
  script:
    - cd backend
    - go test -race -coverprofile=coverage.out ./...
    - go tool cover -html=coverage.out -o coverage.html
  artifacts:
    reports:
      coverage_report:
        coverage_format: cobertura
        path: backend/coverage.xml

test-frontend:
  stage: test
  image: node:18
  script:
    - cd front
    - npm ci
    - npm run test:ci
    - npm run build

# Build Stage
build-backend:
  stage: build
  image: docker:latest
  services:
    - docker:dind
  script:
    - docker login $REGISTRY -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD
    - docker build -t $REGISTRY/backend:$IMAGE_TAG ./backend
    - docker push $REGISTRY/backend:$IMAGE_TAG
  only:
    - main
    - develop

build-frontend:
  stage: build
  image: docker:latest
  services:
    - docker:dind
  script:
    - docker login $REGISTRY -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD
    - docker build -t $REGISTRY/frontend:$IMAGE_TAG ./front
    - docker push $REGISTRY/frontend:$IMAGE_TAG
  only:
    - main
    - develop

# Deployment Stages
deploy-dev:
  stage: deploy-dev
  image: hashicorp/terraform:latest
  script:
    - cd tf
    - terraform init
    - terraform plan -var-file="dev.tfvars"
    - terraform apply -auto-approve -var-file="dev.tfvars"
    - kubectl apply -k kustomize/overlays/dev
  environment:
    name: development
    url: https://dev.sphere-elearning.com
  only:
    - develop

deploy-prod:
  stage: deploy-prod
  image: hashicorp/terraform:latest
  script:
    - cd tf
    - terraform init
    - terraform plan -var-file="prod.tfvars"
    - terraform apply -auto-approve -var-file="prod.tfvars"
    - kubectl apply -k kustomize/overlays/prod
  environment:
    name: production
    url: https://sphere-elearning.com
  when: manual
  only:
    - main
```

## Kustomize Configuration

### Base Configuration

```yaml
# kustomize/base/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
- namespace.yaml
- backend-deployment.yaml
- frontend-deployment.yaml
- services.yaml
- ingress.yaml

configMapGenerator:
- name: app-config
  literals:
  - DATABASE_HOST=postgres-service
  - REDIS_HOST=redis-service
```

### Environment Overlays

```yaml
# kustomize/overlays/prod/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

bases:
- ../../base

namespace: sphere-prod

patchesStrategicMerge:
- replica-patch.yaml
- resource-patch.yaml

configMapGenerator:
- name: app-config
  behavior: merge
  literals:
  - ENVIRONMENT=production
  - LOG_LEVEL=info

images:
- name: backend
  newTag: latest
- name: frontend
  newTag: latest
```

## Monitoring and Observability

### Prometheus Configuration

```yaml
# monitoring/prometheus.yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: sphere-backend
spec:
  selector:
    matchLabels:
      app: backend-api
  endpoints:
  - port: metrics
    path: /metrics
    interval: 30s
```

### Grafana Dashboard

```json
{
  "dashboard": {
    "title": "Sphere E-learning Platform",
    "panels": [
      {
        "title": "Request Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(http_requests_total[5m])"
          }
        ]
      },
      {
        "title": "Response Time",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, http_request_duration_seconds_bucket)"
          }
        ]
      }
    ]
  }
}
```

## Security Configuration

### Network Policies

```yaml
# security/network-policy.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: backend-network-policy
spec:
  podSelector:
    matchLabels:
      app: backend-api
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: frontend-app
    ports:
    - protocol: TCP
      port: 8080
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          name: kube-system
  - to: []
    ports:
    - protocol: TCP
      port: 5432  # PostgreSQL
    - protocol: TCP
      port: 6379  # Redis
```

### Secrets Management

```yaml
# security/secrets.yaml
apiVersion: v1
kind: Secret
metadata:
  name: database-secrets
type: Opaque
stringData:
  postgres-url: "postgresql://user:pass@host:5432/db"
  redis-url: "redis://host:6379/0"
---
apiVersion: v1
kind: Secret
metadata:
  name: jwt-secrets
type: Opaque
stringData:
  access-secret: "your-jwt-access-secret"
  refresh-secret: "your-jwt-refresh-secret"
```

## Disaster Recovery

### Backup Strategy

```bash
#!/bin/bash
# scripts/backup.sh

# PostgreSQL Backup
pg_dump $DATABASE_URL > backup_$(date +%Y%m%d_%H%M%S).sql
az storage blob upload \
  --account-name $STORAGE_ACCOUNT \
  --container-name backups \
  --file backup_*.sql

# Application State Backup
kubectl get all -o yaml > k8s_state_$(date +%Y%m%d_%H%M%S).yaml
```

### Recovery Procedures

```bash
#!/bin/bash
# scripts/restore.sh

# Restore from backup
az storage blob download \
  --account-name $STORAGE_ACCOUNT \
  --container-name backups \
  --name $BACKUP_FILE \
  --file restored_backup.sql

# Apply to database
psql $DATABASE_URL < restored_backup.sql

# Redeploy application
kubectl apply -k kustomize/overlays/prod
```

## Scaling Configuration

### Horizontal Pod Autoscaler

```yaml
# scaling/hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: backend-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: backend-api
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## Deployment Checklist

### Pre-Deployment
- [ ] Run all tests (unit, integration, E2E)
- [ ] Security vulnerability scan
- [ ] Performance testing
- [ ] Database migration scripts ready
- [ ] Backup current state
- [ ] Monitor system health

### Deployment
- [ ] Deploy to staging environment
- [ ] Validate staging deployment
- [ ] Run smoke tests
- [ ] Deploy to production
- [ ] Verify health checks
- [ ] Monitor application metrics

### Post-Deployment
- [ ] Verify all services are running
- [ ] Check application logs
- [ ] Monitor user activity
- [ ] Performance validation
- [ ] Security scan in production
- [ ] Update documentation

---

This deployment architecture ensures reliable, scalable, and secure operations with comprehensive monitoring, backup, and recovery capabilities.
