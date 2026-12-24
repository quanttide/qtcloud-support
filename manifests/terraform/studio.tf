# =============================================================================
# 内部工作台 studio（studio.support.cloud.quanttide.com）
#
# 部署链路（.github/workflows/deploy-studio.yml）：
#   studio/* tag → Actions（format / analyze / test 门禁 + Terraform apply
#   + flutter build web --release）→ 本桶（静态网站托管）
#   → 阿里云 CDN（studio.support.cloud.quanttide.com）→ 内部支持人员浏览器
#
# 说明（对齐 lite.tf / docs.tf）：
#   - 桶私有，CDN 私有回源鉴权（private_oss_auth=on）
#   - 根路径改写只做 ^/$：Flutter Web 无深链路由，只需把 / 改写到 /index.html
#   - 整站 no-cache（工作流上传时统一设置）：main.dart.js 文件名不带内容哈希，
#     长缓存会让发版后浏览器仍跑旧壳
#   - 状态独立（qtcloud-support/studio.tfstate）：与 site / lite / provider / docs
#     并发部署不互相覆盖资源记录
#   - 证书：四层子域须 acme.sh 单域名证书；首次部署只建桶 / CDN / DNS，
#     证书绑定后再单独 apply studio_https_force
# =============================================================================

resource "alicloud_oss_bucket" "studio" {
  bucket            = var.oss_studio_bucket_name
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

resource "alicloud_cdn_domain_new" "studio" {
  domain_name = "studio.support.cloud.quanttide.com"
  cdn_type    = "web"

  sources {
    content  = "${var.oss_studio_bucket_name}.oss-cn-hangzhou.aliyuncs.com"
    type     = "oss"
    port     = 80
    priority = 20
  }
}

# 私有 Bucket 回源开关（l2_oss_key：private_oss_auth=on）
resource "alicloud_cdn_domain_config" "studio_private_back" {
  domain_name   = alicloud_cdn_domain_new.studio.domain_name
  function_name = "l2_oss_key"
  function_args {
    arg_name  = "private_oss_auth"
    arg_value = "on"
  }
}

# 根路径改写：私有回源下 / 回源 403，只把 ^/$ 改写到 /index.html
resource "alicloud_cdn_domain_config" "studio_root_rewrite" {
  domain_name   = alicloud_cdn_domain_new.studio.domain_name
  function_name = "back_to_origin_url_rewrite"
  function_args {
    arg_name  = "source_url"
    arg_value = "^/$"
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

# 强制 HTTPS：证书绑定到 CDN 后打开（首次部署不进 workflow target）
resource "alicloud_cdn_domain_config" "studio_https_force" {
  domain_name   = alicloud_cdn_domain_new.studio.domain_name
  function_name = "https_force"
  function_args {
    arg_name  = "enable"
    arg_value = "on"
  }
}

# ── DNS：CNAME 接入 ─────────────────────────────────────────────────

resource "alicloud_alidns_record" "studio" {
  domain_name = "quanttide.com"
  rr          = "studio.support.cloud"
  type        = "CNAME"
  value       = alicloud_cdn_domain_new.studio.cname
  ttl         = 600
}
