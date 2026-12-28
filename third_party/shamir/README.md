Code in this directory are copied from https://github.com/hashicorp/vault/tree/7684ac9eabe4661fab2abf458c9cfc9d742b27fd/shamir

The only change made is removing the following since it's no-op in our version of Go:

```go
mathrand.Seed(time.Now().UnixNano())
```
