locals {
  project = "knowledge-hub"
  env     = "local"
  service = "shared"
  prefix  = "${local.project}-${local.env}-${local.service}"

  tags = {
    Project   = local.project
    Env       = local.env
    Service   = local.service
    ManagedBy = "terraform"
  }

  # one queue and DLQ each (docs/ARCHITECTURE.md, "Events: SQS")
  queues = {
    index   = { visibility_timeout_seconds = 300 } # item.changed: extraction and embeddings are slow
    cleanup = { visibility_timeout_seconds = 120 } # item.deleted, tenant.deleted
  }
}
