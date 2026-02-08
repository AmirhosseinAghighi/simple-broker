# Kubernetes deployment for Online Stock Brokerage System
# (Infrastructure as Code - per project doc section 3, deployment diagram / page 6)
# Requires: kubectl, Terraform, and a configured Kubernetes provider (e.g. k8s, helm)

terraform {
  required_version = ">= 1.0"
  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.23"
    }
  }
}

provider "kubernetes" {
  # Configure via KUBECONFIG or in-cluster config
  # config_path = "~/.kube/config"
}

# Namespace for brokerage stack
resource "kubernetes_namespace" "brokerage" {
  metadata {
    name = "stock-brokerage"
    labels = {
      app = "stock-brokerage"
    }
  }
}

# NATS - Message Broker
resource "kubernetes_deployment" "nats" {
  metadata {
    name      = "nats"
    namespace = kubernetes_namespace.brokerage.metadata[0].name
  }
  spec {
    replicas = 1
    selector {
      match_labels = { app = "nats" }
    }
    template {
      metadata {
        labels = { app = "nats" }
      }
      spec {
        container {
          name  = "nats"
          image = "nats:2-alpine"
          args  = ["--jetstream", "-m", "8222"]
          port {
            container_port = 4222
            name           = "client"
          }
          port {
            container_port = 8222
            name           = "monitor"
          }
          resources {
            requests = { cpu = "50m", memory = "64Mi" }
            limits   = { cpu = "200m", memory = "256Mi" }
          }
        }
      }
    }
  }
}

resource "kubernetes_service" "nats" {
  metadata {
    name      = "nats"
    namespace = kubernetes_namespace.brokerage.metadata[0].name
  }
  spec {
    selector = { app = "nats" }
    port {
      port        = 4222
      target_port = 4222
      name       = "client"
    }
    port {
      port        = 8222
      target_port = 8222
      name       = "monitor"
    }
    type = "ClusterIP"
  }
}

# PostgreSQL
resource "kubernetes_deployment" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace.brokerage.metadata[0].name
  }
  spec {
    replicas = 1
    selector {
      match_labels = { app = "postgres" }
    }
    template {
      metadata {
        labels = { app = "postgres" }
      }
      spec {
        container {
          name  = "postgres"
          image = "postgres:15-alpine"
          env {
            name  = "POSTGRES_USER"
            value = "broker"
          }
          env {
            name  = "POSTGRES_PASSWORD"
            value = "broker_secret"
          }
          env {
            name  = "POSTGRES_DB"
            value = "brokerage"
          }
          port {
            container_port = 5432
          }
          resources {
            requests = { cpu = "100m", memory = "256Mi" }
            limits   = { cpu = "500m", memory = "512Mi" }
          }
        }
      }
    }
  }
}

resource "kubernetes_service" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace.brokerage.metadata[0].name
  }
  spec {
    selector = { app = "postgres" }
    port {
      port        = 5432
      target_port = 5432
    }
    type = "ClusterIP"
  }
}

# API Gateway (placeholder - point to your image)
resource "kubernetes_deployment" "api_gateway" {
  metadata {
    name      = "api-gateway"
    namespace = kubernetes_namespace.brokerage.metadata[0].name
  }
  spec {
    replicas = 1
    selector {
      match_labels = { app = "api-gateway" }
    }
    template {
      metadata {
        labels = { app = "api-gateway" }
      }
      spec {
        container {
          name  = "api-gateway"
          image = "stock-brokerage/api-gateway:latest"
          port {
            container_port = 8080
            name           = "http"
          }
          port {
            container_port = 9090
            name           = "grpc"
          }
          env {
            name  = "USER_SERVICE_ADDR"
            value = "user-service:50051"
          }
          env {
            name  = "ORDER_SERVICE_ADDR"
            value = "order-service:50052"
          }
          env {
            name  = "MATCHING_ENGINE_ADDR"
            value = "matching-engine:50053"
          }
          env {
            name  = "BLOCKCHAIN_SERVICE_ADDR"
            value = "blockchain-service:50054"
          }
          env {
            name  = "NOTIFICATION_SERVICE_ADDR"
            value = "notification-service:50055"
          }
          resources {
            requests = { cpu = "50m", memory = "64Mi" }
            limits   = { cpu = "200m", memory = "256Mi" }
          }
        }
      }
    }
  }
}

resource "kubernetes_service" "api_gateway" {
  metadata {
    name      = "api-gateway"
    namespace = kubernetes_namespace.brokerage.metadata[0].name
  }
  spec {
    selector = { app = "api-gateway" }
    port {
      port        = 8080
      target_port = 8080
      name       = "http"
    }
    port {
      port        = 9090
      target_port = 9090
      name       = "grpc"
    }
    type = "LoadBalancer"
  }
}

# Placeholder deployments for user, order, matching, blockchain, notification
# can be added similarly; images: stock-brokerage/user-service:latest, etc.
# Monitoring: Prometheus and Grafana can be added via Helm or separate Terraform modules.
