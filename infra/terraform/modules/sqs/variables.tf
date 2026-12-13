variable "name" {
  description = "Queue name. The dead-letter queue is <name>-dlq."
  type        = string
}

variable "visibility_timeout_seconds" {
  description = "How long a received message stays hidden. Longer than the slowest job."
  type        = number

  validation {
    condition     = var.visibility_timeout_seconds > 0 && var.visibility_timeout_seconds <= 43200
    error_message = "Must be 1 to 43200 seconds."
  }
}

variable "max_receive_count" {
  description = "Receives before a message moves to the dead-letter queue."
  type        = number
  default     = 5

  validation {
    condition     = var.max_receive_count >= 1
    error_message = "Must be at least 1."
  }
}
