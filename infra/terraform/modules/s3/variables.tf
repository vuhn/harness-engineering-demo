variable "name" {
  description = "Bucket name."
  type        = string
}

variable "cors_allowed_origins" {
  description = "App origins that may upload and download with presigned URLs."
  type        = set(string)

  validation {
    condition     = length(var.cors_allowed_origins) > 0 && alltrue([for o in var.cors_allowed_origins : can(regex("^https?://[^/*]+$", o))])
    error_message = "Give at least one origin such as http://localhost:3000, with no path and no wildcard."
  }
}

variable "expiring_prefixes" {
  description = "Objects under these key prefixes are deleted after the given number of days."
  type        = map(number)
  default     = {}
}
