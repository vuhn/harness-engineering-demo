output "url" {
  description = "Queue URL."
  value       = aws_sqs_queue.this.url
}

output "arn" {
  description = "Queue ARN."
  value       = aws_sqs_queue.this.arn
}

output "dead_letter_url" {
  description = "Dead-letter queue URL."
  value       = aws_sqs_queue.dead_letter.url
}
