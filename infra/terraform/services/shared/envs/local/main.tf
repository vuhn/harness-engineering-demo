# One private bucket per env (docs/ARCHITECTURE.md, "File upload and S3").
module "files" {
  source = "../../../../modules/s3"

  name                 = "${local.prefix}-files"
  cors_allowed_origins = var.cors_allowed_origins
  expiring_prefixes    = { "tmp/" = 1 }
}

module "queue" {
  source   = "../../../../modules/sqs"
  for_each = local.queues

  name                       = "${local.prefix}-${each.key}"
  visibility_timeout_seconds = each.value.visibility_timeout_seconds
}
