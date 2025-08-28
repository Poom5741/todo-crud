# Deployment Infrastructure Overview

## Introduction

The Sphere E-learning platform deployment infrastructure is built on Azure Cloud with Kubernetes orchestration, providing scalable, reliable, and secure hosting for all system components. The infrastructure follows Infrastructure as Code (IaC) principles using Terraform and implements GitOps deployment practices.

## Infrastructure Architecture

```mermaid
graph TB
    subgraph "Azure Cloud"
        subgraph "AKS Cluster"
            INGRESS[Ingress Controller]
            BE_PODS[Backend Pods]
            FE_PODS[Frontend Pods]
            BO_PODS[Backoffice Pods]
        end

        subgraph "Managed Services"
            ADB[(Azure Database<br/>PostgreSQL)]
            ACR[Azure Container<br/>Registry]
            STORAGE[Azure Blob<br/>Storage]
            REDIS[(Azure Cache<br/>Redis)]
        end

        subgraph "Monitoring"
            MONITOR[Azure Monitor]
            INSIGHTS[Application Insights]
            LOG_ANALYTICS[Log Analytics]
        end
    end

    subgraph "External Services"
        CDN[Azure CDN]
        DNS[Azure DNS]
        GATEWAY[Application Gateway]
    end

    GATEWAY --> INGRESS
    INGRESS --> BE_PODS
    INGRESS --> FE_PODS
    INGRESS --> BO_PODS

    BE_PODS --> ADB
    BE_PODS --> REDIS
    BE_PODS --> STORAGE
    BO_PODS --> ADB

    MONITOR --> BE_PODS
    MONITOR --> FE_PODS
    INSIGHTS --> LOG_ANALYTICS
```

## Kubernetes Configuration

### Namespace Organization

```yaml
# namespace-backend.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: sphere-backend
  labels:
    environment: production
    component: backend

---
# namespace-frontend.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: sphere-frontend
  labels:
    environment: production
    component: frontend

---
# namespace-backoffice.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: sphere-backoffice
  labels:
    environment: production
    component: backoffice
```

### Backend Deployment

```yaml
# backend-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: backend-api
  namespace: sphere-backend
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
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
            - name: JWT_SECRET
              valueFrom:
                secretKeyRef:
                  name: auth-secrets
                  key: jwt-secret
          resources:
            requests:
              memory: "256Mi"
              cpu: "200m"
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
# backend-service.yaml
apiVersion: v1
kind: Service
metadata:
  name: backend-service
  namespace: sphere-backend
spec:
  selector:
    app: backend-api
  ports:
    - protocol: TCP
      port: 80
      targetPort: 8080
  type: ClusterIP
```

### Frontend Deployment

```yaml
# frontend-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: frontend-app
  namespace: sphere-frontend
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
            - name: NEXT_PUBLIC_CDN_URL
              value: "https://cdn.sphere-elearning.com"
          resources:
            requests:
              memory: "128Mi"
              cpu: "100m"
            limits:
              memory: "256Mi"
              cpu: "200m"
```

### Ingress Configuration

```yaml
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: sphere-ingress
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/rate-limit: "100"
spec:
  tls:
    - hosts:
        - sphere-elearning.com
        - api.sphere-elearning.com
        - admin.sphere-elearning.com
      secretName: sphere-tls-cert
  rules:
    - host: sphere-elearning.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: frontend-service
                port:
                  number: 80
    - host: api.sphere-elearning.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: backend-service
                port:
                  number: 80
    - host: admin.sphere-elearning.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: backoffice-service
                port:
                  number: 80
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
    resource_group_name  = "sphere-terraform-rg"
    storage_account_name = "sphereterraformstate"
    container_name      = "tfstate"
    key                 = "production.terraform.tfstate"
  }
}

provider "azurerm" {
  features {}
}

# Resource Group
resource "azurerm_resource_group" "sphere" {
  name     = "sphere-elearning-rg"
  location = "East US"
  tags = {
    Environment = "production"
    Project     = "sphere-elearning"
  }
}

# AKS Cluster
resource "azurerm_kubernetes_cluster" "sphere_aks" {
  name                = "sphere-aks"
  location            = azurerm_resource_group.sphere.location
  resource_group_name = azurerm_resource_group.sphere.name
  dns_prefix         = "sphere-aks"

  default_node_pool {
    name       = "default"
    node_count = 3
    vm_size    = "Standard_D2_v2"

    upgrade_settings {
      max_surge = "10%"
    }
  }

  identity {
    type = "SystemAssigned"
  }

  network_profile {
    network_plugin = "kubenet"
    load_balancer_sku = "standard"
  }

  tags = {
    Environment = "production"
  }
}
```

### Database Infrastructure

```hcl
# database.tf
resource "azurerm_postgresql_flexible_server" "sphere_postgres" {
  name                   = "sphere-postgres"
  resource_group_name    = azurerm_resource_group.sphere.name
  location              = azurerm_resource_group.sphere.location
  version               = "13"
  delegated_subnet_id   = azurerm_subnet.database_subnet.id
  private_dns_zone_id   = azurerm_private_dns_zone.postgres.id
  administrator_login    = var.postgres_admin_username
  administrator_password = var.postgres_admin_password
  zone                  = "1"

  storage_mb = 32768
  sku_name   = "GP_Standard_D2s_v3"

  backup_retention_days        = 7
  geo_redundant_backup_enabled = true

  high_availability {
    mode                      = "ZoneRedundant"
    standby_availability_zone = "2"
  }

  maintenance_window {
    day_of_week  = 0
    start_hour   = 8
    start_minute = 0
  }

  tags = {
    Environment = "production"
  }
}

resource "azurerm_postgresql_flexible_server_database" "sphere_db" {
  name      = "sphere_elearning"
  server_id = azurerm_postgresql_flexible_server.sphere_postgres.id
  collation = "en_US.utf8"
  charset   = "utf8"
}
```

### Container Registry

```hcl
# container-registry.tf
resource "azurerm_container_registry" "sphere_acr" {
  name                = "sphereregistry"
  resource_group_name = azurerm_resource_group.sphere.name
  location           = azurerm_resource_group.sphere.location
  sku                = "Premium"
  admin_enabled      = true

  georeplications {
    location                = "West US"
    zone_redundancy_enabled = true
    tags                    = {}
  }

  tags = {
    Environment = "production"
  }
}

# Grant AKS access to ACR
resource "azurerm_role_assignment" "aks_acr_pull" {
  scope                = azurerm_container_registry.sphere_acr.id
  role_definition_name = "AcrPull"
  principal_id         = azurerm_kubernetes_cluster.sphere_aks.kubelet_identity[0].object_id
}
```

## CI/CD Pipeline

### GitLab CI Configuration

```yaml
# .gitlab-ci.yml
stages:
  - test
  - build
  - deploy

variables:
  DOCKER_DRIVER: overlay2
  DOCKER_TLS_CERTDIR: "/certs"

# Test stage
test:backend:
  stage: test
  image: golang:1.20
  script:
    - cd backend
    - go mod download
    - go test -race -coverprofile=coverage.out ./...
    - go tool cover -html=coverage.out -o coverage.html
  artifacts:
    reports:
      coverage_report:
        coverage_format: cobertura
        path: backend/coverage.xml
    paths:
      - backend/coverage.html

test:frontend:
  stage: test
  image: node:18
  script:
    - cd front
    - npm ci
    - npm run test:coverage
    - npm run lint
    - npm run type-check
  artifacts:
    reports:
      junit: front/junit.xml
      coverage_report:
        coverage_format: cobertura
        path: front/coverage/cobertura-coverage.xml

# Build stage
build:backend:
  stage: build
  image: docker:20.10.16
  services:
    - docker:20.10.16-dind
  script:
    - docker login -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD $CI_REGISTRY
    - cd backend
    - docker build -t $CI_REGISTRY_IMAGE/backend:$CI_COMMIT_SHA .
    - docker push $CI_REGISTRY_IMAGE/backend:$CI_COMMIT_SHA
    - docker tag $CI_REGISTRY_IMAGE/backend:$CI_COMMIT_SHA $CI_REGISTRY_IMAGE/backend:latest
    - docker push $CI_REGISTRY_IMAGE/backend:latest
  only:
    - main

build:frontend:
  stage: build
  image: docker:20.10.16
  services:
    - docker:20.10.16-dind
  script:
    - docker login -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD $CI_REGISTRY
    - cd front
    - docker build -t $CI_REGISTRY_IMAGE/frontend:$CI_COMMIT_SHA .
    - docker push $CI_REGISTRY_IMAGE/frontend:$CI_COMMIT_SHA
    - docker tag $CI_REGISTRY_IMAGE/frontend:$CI_COMMIT_SHA $CI_REGISTRY_IMAGE/frontend:latest
    - docker push $CI_REGISTRY_IMAGE/frontend:latest
  only:
    - main

# Deploy stage
deploy:production:
  stage: deploy
  image: bitnami/kubectl:latest
  script:
    - kubectl config use-context sphere-aks
    - kubectl set image deployment/backend-api backend=$CI_REGISTRY_IMAGE/backend:$CI_COMMIT_SHA -n sphere-backend
    - kubectl set image deployment/frontend-app frontend=$CI_REGISTRY_IMAGE/frontend:$CI_COMMIT_SHA -n sphere-frontend
    - kubectl rollout status deployment/backend-api -n sphere-backend
    - kubectl rollout status deployment/frontend-app -n sphere-frontend
  environment:
    name: production
    url: https://sphere-elearning.com
  only:
    - main
  when: manual
```

## Monitoring and Alerting

### Azure Monitor Configuration

```yaml
# monitoring/prometheus-config.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: prometheus-config
  namespace: monitoring
data:
  prometheus.yml: |
    global:
      scrape_interval: 15s
      evaluation_interval: 15s

    rule_files:
      - "*.rules"

    scrape_configs:
      - job_name: 'kubernetes-apiservers'
        kubernetes_sd_configs:
        - role: endpoints
        scheme: https
        tls_config:
          ca_file: /var/run/secrets/kubernetes.io/serviceaccount/ca.crt
        bearer_token_file: /var/run/secrets/kubernetes.io/serviceaccount/token

      - job_name: 'backend-api'
        kubernetes_sd_configs:
        - role: endpoints
        relabel_configs:
        - source_labels: [__meta_kubernetes_service_name]
          action: keep
          regex: backend-service
```

### Application Insights

```go
// Instrumentation configuration
func setupTelemetry(cfg *config.Config) {
    // Initialize Application Insights
    exporter, err := azureexporter.New(azureexporter.Options{
        InstrumentationKey: cfg.Telemetry.InstrumentationKey,
    })
    if err != nil {
        log.Fatal(err)
    }

    // Setup trace provider
    tp := trace.NewTracerProvider(
        trace.WithBatcher(exporter),
        trace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String("sphere-backend"),
            semconv.ServiceVersionKey.String(cfg.App.Version),
        )),
    )
    otel.SetTracerProvider(tp)

    // Setup metrics
    pusher := controller.New(
        processor.NewFactory(
            selector.NewWithHistogramDistribution(),
            exporter,
        ),
        controller.WithExporter(exporter),
        controller.WithCollectPeriod(2*time.Second),
    )
    global.SetMeterProvider(pusher)
    pusher.Start(context.Background())
}
```

## Security Configuration

### Network Security Groups

```hcl
# security.tf
resource "azurerm_network_security_group" "sphere_nsg" {
  name                = "sphere-nsg"
  location            = azurerm_resource_group.sphere.location
  resource_group_name = azurerm_resource_group.sphere.name

  security_rule {
    name                       = "AllowHTTPS"
    priority                   = 1001
    direction                  = "Inbound"
    access                     = "Allow"
    protocol                   = "Tcp"
    source_port_range          = "*"
    destination_port_range     = "443"
    source_address_prefix      = "*"
    destination_address_prefix = "*"
  }

  security_rule {
    name                       = "AllowHTTP"
    priority                   = 1002
    direction                  = "Inbound"
    access                     = "Allow"
    protocol                   = "Tcp"
    source_port_range          = "*"
    destination_port_range     = "80"
    source_address_prefix      = "*"
    destination_address_prefix = "*"
  }
}
```

### SSL Certificate Management

```yaml
# cert-manager/cluster-issuer.yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@sphere-elearning.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
      - http01:
          ingress:
            class: nginx
```

## Backup and Disaster Recovery

### Database Backup Strategy

```bash
#!/bin/bash
# Automated backup script running in CronJob

# PostgreSQL backup to Azure Blob Storage
pg_dump -h $POSTGRES_HOST -U $POSTGRES_USER -d $POSTGRES_DB \
  --format=custom --compress=9 \
  --file=/tmp/backup_$(date +%Y%m%d_%H%M%S).dump

# Upload to Azure Blob Storage
az storage blob upload \
  --account-name $STORAGE_ACCOUNT \
  --container-name database-backups \
  --name postgres/backup_$(date +%Y%m%d_%H%M%S).dump \
  --file /tmp/backup_$(date +%Y%m%d_%H%M%S).dump \
  --auth-mode login

# Cleanup local backup file
rm /tmp/backup_$(date +%Y%m%d_%H%M%S).dump
```

This deployment infrastructure ensures highly available, scalable, and secure hosting of the Sphere E-learning platform with comprehensive monitoring, automated deployment, and disaster recovery capabilities.
