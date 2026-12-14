# Baseline: platform-admin

Recorded by T1 on 2026-12-14, on `main` at `0719b59`, before any change to a service.

## Project check
`scripts/check.sh` passed, with a temporary npm cache (`npm_config_cache`): the default cache on that machine gives `EACCES`.

## Tests
Integration tests (`TestIntegration*`) are listed but the project check does not run them.

`src/services/go/api`:

- TestAllowListAuthorizer
- TestCheckRejectsViolations
- TestGreetingProvider
- TestIntegrationConstraints
- TestIntegrationQueriesUseIndexes
- TestIntegrationSeedTwiceChangesNothing
- TestIntegrationUpDownUp
- TestLayerImports
- TestSayHello
- TestSayHello
- TestSayHelloEndToEnd
- TestStructValidator
- TestStructValidator_ErrorDoesNotEchoValue
- TestStructValidator_NonStructIsNotInvalidInput
- TestToSayHelloInput
- TestToSayHelloResponse
- TestToStatus

`src/services/go/gateway`:

- TestAPIDownIsGeneric
- TestAPIMetadataStaysBehindTheGateway
- TestBuildSetsReadHeaderTimeout
- TestDropHeader
- TestGreetingEndToEnd
- TestHandleError
- TestImports
- TestLoadConfig
- TestOnlyAuthorizationIsForwarded
- TestViolationRejects

`src/services/frontend/admin`:

- src/App.test.tsx > the home page lists the sample tenants with their status
- src/App.test.tsx > an unknown address goes to the home page
- src/layout/AdminLayout.test.tsx > the menu highlights the section in the address
- src/layout/AdminLayout.test.tsx > a wide screen shows the menu without a menu button
- src/layout/AdminLayout.test.tsx > a narrow screen keeps the menu closed until its button opens it

## Responses
`api` and `gateway` run locally.

```text
$ curl -i '/v1/greeting?name=Ada'
HTTP/1.1 200 OK
Content-Type: application/json
Content-Length: 24

{"message":"hello, Ada"}

$ curl -i '/v1/greeting'
HTTP/1.1 200 OK
Content-Type: application/json
Content-Length: 19

{"message":"hello"}

$ curl -i '/healthz'
HTTP/1.1 200 OK
Content-Length: 0


```
