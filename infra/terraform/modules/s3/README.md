# s3

A private bucket: public access blocked, ACLs disabled, encrypted at rest, CORS for the app origins only, optional expiry by key prefix.

Not yet here: `prevent_destroy`, which the first `dev` or `prod` env needs.

```hcl
module "files" {
  source = "../../../../modules/s3"

  name                 = "knowledge-hub-local-shared-files"
  cors_allowed_origins = ["http://localhost:3000"]
  expiring_prefixes    = { "tmp/" = 1 }
}
```
