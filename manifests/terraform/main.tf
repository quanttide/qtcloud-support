# 应用级资源命名：<app>-<env>（系统级资源由 quanttide-platform 管理）
locals {
  app_name_prefix = "${var.project}-${var.environment}"
}

variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud-support"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

variable "oss_site_bucket_name" {
  description = "对外展示站 site 桶名（OSS 全局唯一；静态网站模式）"
  type        = string
  default     = "qtcloud-support-site"
}

variable "oss_lite_bucket_name" {
  description = "内部轻端 lite 桶名（OSS 全局唯一；静态网站模式）"
  type        = string
  default     = "qtcloud-support-lite"
}

variable "oss_docs_bucket" {
  description = "产品文档 docs 桶名（OSS 全局唯一；静态网站模式）"
  type        = string
  default     = "qtcloud-support-docs"
}

variable "oss_studio_bucket_name" {
  description = "内部工作台 studio 桶名（OSS 全局唯一；静态网站模式）"
  type        = string
  default     = "qtcloud-support-studio"
}

# ── provider（服务端端位）需要的变量 ────────────────────────────────

variable "image" {
  description = "FC 容器镜像（ACR 地址）。由 CI 注入，实例地址属敏感信息不写默认值"
  type        = string
}

variable "oss_data_bucket" {
  description = "provider 运行时数据桶（私有；支持云的数据面正本，本版尚无对象）"
  type        = string
  default     = "qtcloud-support-provider"
}

variable "oss_endpoint" {
  description = "provider 运行时 OSS 接入点（FC 环境变量 QTCLOUD_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 访问数据桶的 AccessKey ID（注入 FC 环境变量 QTCLOUD_OSS_ACCESS_KEY_ID；会明文落 tfstate，后续换角色注入）"
  type        = string
  sensitive   = true
}

variable "oss_access_key_secret" {
  description = "provider 访问数据桶的 AccessKey Secret（注入 FC 环境变量 QTCLOUD_OSS_ACCESS_KEY_SECRET；会明文落 tfstate，后续换角色注入）"
  type        = string
  sensitive   = true
}

variable "api_base_url" {
  description = "API 网关基址（FC 环境变量 QTCLOUD_SUPPORT_API_BASE_URL）；身份云地址由它派生为 <base>/qtcloud-auth"
  type        = string
  default     = "https://api.quanttide.com"
}

variable "fc_memory" {
  description = "FC 函数内存（MB）"
  type        = number
  default     = 512
}

variable "fc_timeout" {
  description = "FC 函数超时（秒）"
  type        = number
  default     = 60
}

# 平台远程状态：资源组等系统级资源引用（state 在 env:/quanttide-platform/terraform.tfstate，prefix 为 OSS backend 默认）
data "terraform_remote_state" "platform" {
  backend = "oss"
  config = {
    bucket   = "quanttide-terraform-state"
    key      = "quanttide-platform/terraform.tfstate"
    region   = "cn-hangzhou"
    endpoint = "oss-cn-hangzhou.aliyuncs.com"
  }
}

terraform {
  required_version = ">= 1.5.0"
  required_providers {
    alicloud = {
      source  = "aliyun/alicloud"
      version = "~> 1.240"
    }
  }
  backend "oss" {
    bucket   = "quanttide-terraform-state"
    key      = "qtcloud-support/terraform.tfstate"
    region   = "cn-hangzhou"
    endpoint = "oss-cn-hangzhou.aliyuncs.com"
  }
}

provider "alicloud" {
  region = var.region
}
