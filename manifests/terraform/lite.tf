# =============================================================================
# 内部轻端 lite（lite.support.cloud.quanttide.com）
#
# 部署链路（.github/workflows/deploy-lite.yml）：
#   lite/* tag → Actions（terraform apply + npm ci + vite build + ossutil cp）
#   → 本桶（静态网站托管）→ 阿里云 CDN（lite.support.cloud.quanttide.com）
#
# 说明（对齐 site.tf 与 qtcloud-market 的 lite.tf）：
#   - 桶私有，CDN 私有回源鉴权（private_oss_auth=on）
#   - 根路径改写：私有回源下 / 会 403，改写到 /index.html
#   - 证书：四层子域，须 acme.sh 单域名证书；https_force 资源就位但首次不进 target
#   - 站上只放脱敏种子数据，完整工作日志在领域仓 data/journal
# =============================================================================

resource "alicloud_oss_bucket" "lite" {
  bucket            = var.oss_lite_bucket_name
  storage_class     = "Standard"
  resource_group_id = data.terraform_remote_state.platform.outputs.resource_group_id
  tags = {
    project     = var.project
    environment = var.environment
  }

  website {
    index_document = "index.html"
    error_document = "index.html"
  }
}

resource "alicloud_cdn_domain_new" "lite" {
  domain_name = "lite.support.cloud.quanttide.com"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_lite_bucket_name}.oss-cn-hangzhou.aliyuncs.com"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

resource "alicloud_cdn_domain_config" "lite_private_back" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

resource "alicloud_cdn_domain_config" "lite_root_rewrite" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
  function_name = "back_to_origin_url_rewrite"
  function_args {
    arg_name  = "source_url"
    arg_value = "^/(?!index\\.html$|assets/).*"
  }
  function_args {
    arg_name  = "target_url"
    arg_value = "/index.html"
  }
  function_args {
    arg_name  = "flag"
    arg_value = "break"
  }
}

# 强制 HTTPS：证书绑定到 CDN 后再打开（首次部署不进 workflow target）
resource "alicloud_cdn_domain_config" "lite_https_force" {
  domain_name   = alicloud_cdn_domain_new.lite.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

# ── DNS：CNAME 接入 ─────────────────────────────────────────────────

resource "alicloud_alidns_record" "lite" {
  domain_name = "quanttide.com"
  rr          = "lite.support.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.lite.cname
  ttl         = 600
}
