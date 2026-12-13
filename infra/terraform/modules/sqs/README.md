# sqs

A standard queue with its dead-letter queue and redrive policy, both encrypted, with long polling. A per-message delay (`DelaySeconds`) is set by the sender, not here.

```hcl
module "queue" {
  source = "../../../../modules/sqs"

  name                       = "knowledge-hub-local-shared-index"
  visibility_timeout_seconds = 300
}
```
