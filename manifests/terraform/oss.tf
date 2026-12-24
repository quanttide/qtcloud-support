# ============================================================
# provider 运行时数据桶（私有）
#
# 命名对齐 gallery 的数据桶约定 <应用>-provider。本版 provider 只有服务骨架与
# 身份回查（/healthz、/version、/me），桶先按约定建好并注入 FC 环境变量，
# 支持云的数据面对象（工单、工作日志、解决方案）下一版才写进来。
# ============================================================

resource "alicloud_oss_bucket" "data" {
  bucket = var.oss_data_bucket

  tags = {
    project     = var.project
    environment = var.environment
  }
}

# 桶私有：读写在 FC 内完成，不对外直连
resource "alicloud_oss_bucket_acl" "data" {
  bucket = alicloud_oss_bucket.data.bucket
  acl    = "private"
}
