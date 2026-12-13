variable "region" {
  description = "AWS region."
  type        = string
}

variable "aws_endpoint_url" {
  description = "URL of the local AWS emulator."
  type        = string

  validation {
    condition     = can(regex("^http://(localhost|127\\.0\\.0\\.1):[0-9]+$", var.aws_endpoint_url))
    error_message = "The local env only targets an emulator on this machine."
  }
}

variable "cors_allowed_origins" {
  description = "App origins that may upload and download files."
  type        = set(string)
}
