provider "aws" {
  region                      = var.region
  access_key                  = "test" # fake: the emulator accepts anything
  secret_key                  = "test"
  s3_use_path_style           = true
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true

  # list every service the root uses
  endpoints {
    s3  = var.aws_endpoint_url
    sqs = var.aws_endpoint_url
    sts = var.aws_endpoint_url
  }

  default_tags {
    tags = local.tags
  }
}
