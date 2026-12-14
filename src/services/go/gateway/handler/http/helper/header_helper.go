package helper

// DropHeader is the header matcher of both directions: no client header becomes
// gRPC metadata and no gRPC header or trailer reaches the client, although
// grpc-gateway forwards both by default. Towards the api service it still forwards Authorization and adds x-forwarded-host and
// x-forwarded-for itself.
func DropHeader(string) (string, bool) { return "", false }
