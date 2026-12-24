# ============================================================
# provider（qtcloud-support 客户支持云服务端）—— 阿里云 FC 3.0 容器部署
#
# 本版是服务骨架：/healthz（存活）、/version（版本号）、/me（身份回查）。
# 写入数据面的对象留给下一版，桶 qtcloud-support-provider（私有）已按约定建好，
# 驱动经环境变量注入：QTCLOUD_SUPPORT_STORE_DRIVER=oss、_STORE_PATH=桶名
# （语义见 src/provider/internal/config/config.go）。
# 凭证按 gallery 的约定经 QTCLOUD_OSS_* 注入函数环境变量：静态 AK/SK 会明文
# 落 tfstate，注释写明，后续换角色注入。
#
# 身份云地址由 QTCLOUD_SUPPORT_API_BASE_URL 派生成 <base>/qtcloud-auth，
# 服务端拿请求头的 Bearer 回查 /userinfo；身份判定不本地化。
#
# 触发器 authType=anonymous：边缘不验签，由应用层回 401（接入身份云后的固定形状）。
# ============================================================

# FC 默认角色：函数执行身份
resource "alicloud_ram_role" "fc" {
  role_name = "${local.app_name_prefix}-fc"
  assume_role_policy_document = jsonencode({
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = ["fc.aliyuncs.com"] }
    }]
    Version = "1"
  })
  description = "Function Compute 默认角色（qtcloud-support provider）"
}

resource "alicloud_fcv3_function" "this" {
  function_name   = local.app_name_prefix
  description     = "qtcloud-support 客户支持云服务端（骨架与身份回查）"
  runtime         = "custom-container"
  handler         = "index.handler"
  cpu             = 0.5
  memory_size     = var.fc_memory
  disk_size       = 512
  timeout         = var.fc_timeout
  internet_access = true
  role            = alicloud_ram_role.fc.arn

  custom_container_config {
    image = var.image
    port  = 8080
  }

  # 与 src/provider/internal/config/config.go 的变量表逐项对齐：
  # oss 驱动下 STORE_PATH 是桶名，对象键单独走 STORE_KEY。
  environment_variables = {
    QTCLOUD_SUPPORT_API_BASE_URL  = var.api_base_url
    QTCLOUD_SUPPORT_STORE_DRIVER  = "oss"
    QTCLOUD_SUPPORT_STORE_PATH    = alicloud_oss_bucket.data.bucket
    QTCLOUD_SUPPORT_STORE_KEY     = "support.json"
    QTCLOUD_SUPPORT_LOG_FORMAT    = "json"
    QTCLOUD_OSS_ENDPOINT          = var.oss_endpoint
    QTCLOUD_OSS_ACCESS_KEY_ID     = var.oss_access_key_id
    QTCLOUD_OSS_ACCESS_KEY_SECRET = var.oss_access_key_secret
  }

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# HTTP 触发器：网关接入前的直连入口
resource "alicloud_fcv3_trigger" "http" {
  function_name = alicloud_fcv3_function.this.function_name
  trigger_name  = "http"
  trigger_type  = "http"
  qualifier     = "LATEST"
  trigger_config = jsonencode({
    authType = "anonymous"
    methods  = ["GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS"]
  })
}
