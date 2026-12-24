# =============================================================================
# 对外展示站 site（support.cloud.quanttide.com）
#
# 部署链路（.github/workflows/deploy-site.yml）：
#   site/* tag → Actions（terraform apply + npm ci + vite build + ossutil cp）
#   → 本桶（静态网站托管）→ 阿里云 CDN（support.cloud.quanttide.com）
#
# 说明（对齐原 apps/qtsupport 的 site-bucket.tf + cdn.tf；该仓 2026-12 下线归档，此处仅记来源）：
#   - 桶私有，CDN 私有回源鉴权（private_oss_auth=on）
#   - 根路径改写：私有回源下 / 会 403，改写到 /index.html
#   - 证书：support.cloud.quanttide.com 是三层子域，*.quanttide.com 泛域名不覆盖，
#     须 acme.sh 单域名证书；https_force 资源就位但首次不进 workflow target
#   - 前置：quanttide.com 已完成 ICP 备案
# =============================================================================

resource "alicloud_oss_bucket" "site" {
  bucket            = var.oss_site_bucket_name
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

resource "alicloud_cdn_domain_new" "site" {
  domain_name = "support.cloud.quanttide.com"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_site_bucket_name}.oss-cn-hangzhou.aliyuncs.com"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

resource "alicloud_cdn_domain_config" "site_private_back" {
  domain_name   = alicloud_cdn_domain_new.site.domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

resource "alicloud_cdn_domain_config" "site_root_rewrite" {
  domain_name   = alicloud_cdn_domain_new.site.domain_name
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
resource "alicloud_cdn_domain_config" "site_https_force" {
  domain_name   = alicloud_cdn_domain_new.site.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

# ── DNS：CNAME 接入 ─────────────────────────────────────────────────

resource "alicloud_alidns_record" "site" {
  domain_name = "quanttide.com"
  rr          = "support.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.site.cname
  ttl         = 600
}
