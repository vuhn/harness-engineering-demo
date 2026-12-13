output "files_bucket" {
  description = "Name of the files bucket."
  value       = module.files.name
}

output "queue_urls" {
  description = "Queue URLs by purpose."
  value       = { for k, q in module.queue : k => q.url }
}

output "dead_letter_queue_urls" {
  description = "Dead-letter queue URLs by purpose."
  value       = { for k, q in module.queue : k => q.dead_letter_url }
}
