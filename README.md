<p align="center"><img src=".github/social-preview.png" width="420" alt="laravel-go-grpc"></p>

## Introduction

`laravel-go-grpc` adds gRPC, gRPC-Web, and ConnectRPC to [Laravel for Go](https://laravel.com/go/) (`go.laravel.com`), powered by [Buf](https://buf.build/) and [Connect](https://connectrpc.com/). Your services mount directly on Laravel's router so every unary and streaming RPC shares your routes, middleware, policies, validation rules, and tracing context.

- Root (`package grpc`): Laravel `Package` entrypoint (`grpc.New`) registering `proto:install` and `proto:build`.
- `pkg/router`: Mount ConnectRPC service handlers onto `*routing.Router` at their canonical procedure paths.
- `pkg/middleware`: Translate upstream Laravel middleware failures into protocol-native Connect, gRPC, or gRPC-Web errors.
- `pkg/interceptor`: Translate errors returned from unary and streaming handlers into typed `*connect.Error` values.
- `pkg/connecterr`: Map Laravel errors, context cancellations, and HTTP status codes to Connect codes while sanitizing 5xx details.
- `pkg/console`: Laravel console commands (`proto:install` and `proto:build`) under `pkg/console/cmd/{install,build}`.

## Why

Laravel's built-in JSON responses work well for simple endpoints, but hand-maintained JSON payloads drift as your application grows. Protobuf and ConnectRPC give you a single source of truth without leaving Laravel:

- **One schema, zero drift**: Define requests, responses, and services once in `.proto` files. `proto:build` generates matching Go handlers and TypeScript clients so your server and browser code stay in sync at compile time.
- **Language-agnostic contracts**: Share the same `.proto` schemas with Go services, browser apps, mobile clients, or external consumers. Every language generates its own typed client with no hand-written DTOs.
- **Safe schema evolution**: Numbered Protobuf fields keep payloads forward- and backward-compatible across deploys, while `buf` enforces consistent naming and catches breaking changes before you ship.
- **Three protocols, native Laravel**: One handler serves gRPC, gRPC-Web, and Connect JSON on the same path, running right through your Laravel routes, middleware, policies, and validation rules.

## Installation

Add the package to your Laravel for Go application (requires Go 1.27 or later):

```bash
go get github.com/uthereal/laravel-go-grpc
```

Register `grpc.New()` in `bootstrap/app.go` and pass your API routes to `Routes.Bare` so gRPC, gRPC-Web, and Connect clients share the root procedure paths:

```go
package bootstrap

import (
	"go.laravel.com"

	"github.com/uthereal/laravel-go-grpc"

	"myapp/resources"
	"myapp/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Bare:   routes.API,
			Health: "/up",
		},
		Views: resources.Views,
		Packages: []laravel.Package{
			grpc.New(),
		},
	}
}
```

## Scaffolding Buf configuration

Run `proto:install` to create `./proto/buf.yaml` and `./proto/buf.gen.yaml` with Buf v2 defaults (`protoc-gen-go` and `protoc-gen-connect-go` enabled):

```bash
go run . proto:install --install-tools
```

Pass `--protoc-gen-es` to generate TypeScript clients into `genproto/ts/`. With `--install-tools`, `proto:install` installs `github.com/uthereal/protoc-gen-es-wasm/cmd/protoc-gen-es@latest` so TypeScript code generation works without Node.js or npm.

| Flag | Default | Description |
| --- | --- | --- |
| `--out` | `genproto` | Output directory relative to the application base path |
| `--go-module` | From `go.mod` | Override the Go module path used for `go_package_prefix` |
| `--protoc-gen-go` | `true` | Include `protoc-gen-go` in `proto/buf.gen.yaml` |
| `--protoc-gen-connect-go` | `true` | Include `protoc-gen-connect-go` in `proto/buf.gen.yaml` |
| `--protoc-gen-es` | `false` | Include `protoc-gen-es` in `proto/buf.gen.yaml` |
| `--install-tools` | `false` | Install `buf` and selected plugins via `go install` |
| `--force` | `false` | Overwrite existing `proto/buf.yaml` and `proto/buf.gen.yaml` |

## Building schemas

Compile your `.proto` schemas with `proto:build`:

```bash
go run . proto:build
```

`proto:build` runs `buf dep update` when `proto/buf.lock` is missing (or when `--deps` is passed), lints schemas with `buf lint` (disable with `--lint=false`), and runs `buf generate`.

## Mounting services

Mount generated Connect handlers in `routes/api.go` with `router.New`, `interceptor.New`, and `Mount` (or `MountAll`):

```go
package routes

import (
	"connectrpc.com/connect"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/uthereal/laravel-go-grpc/pkg/interceptor"
	"github.com/uthereal/laravel-go-grpc/pkg/router"

	"myapp/genproto/go/inspire/inspireconnect"
	"myapp/rpc/inspire"
)

func API(route *routing.Router, _ *config.Config) {
	path, handler := inspireconnect.NewInspireServiceHandler(
		inspire.NewHandler(),
		connect.WithInterceptors(interceptor.New()),
	)

	rpcRouter, err := router.New(route)
	if err != nil {
		panic(err)
	}
	_, err = rpcRouter.Mount(router.Service{Path: path, Handler: handler})
	if err != nil {
		panic(err)
	}
}
```

`router.New` prepends `middleware.New()` ahead of any middleware passed via `router.WithMiddleware(...)`. On parent route groups with authentication or throttling middleware, place `middleware.New()` first so failures serialize in the client's RPC protocol instead of HTML redirects.

## Error translation

| Error | Connect code | Notes |
| --- | --- | --- |
| `*connect.Error` | Preserved | Passed through unchanged |
| `context.Canceled` | `canceled` | Preserved |
| `context.DeadlineExceeded` | `deadline_exceeded` | Preserved |
| `auth.ErrUnauthenticated` | `unauthenticated` | HTTP `401` |
| `*auth.Denial` (`403` / `404`) | `permission_denied` / `not_found` | Message preserved |
| 4xx `*web.Error` or `StatusCode() int` | Mapped (`invalid_argument`, `resource_exhausted`, etc.) | Headers such as `Retry-After` preserved |
| 5xx or unexpected error | `internal` / mapped 5xx code | Message sanitized to standard HTTP status text |

## Browser TypeScript clients

With `--protoc-gen-es`, `proto:install` creates `package.json` (or adds missing Connect Web dependencies without overwriting pinned versions):

- `@bufbuild/protobuf`
- `@connectrpc/connect`
- `@connectrpc/connect-web`

Install them with your JavaScript package manager (`npm`, `pnpm`, `yarn`, or `bun`), then create a typed client pointing at your application origin:

```ts
import {createClient} from '@connectrpc/connect';
import {createConnectTransport} from '@connectrpc/connect-web';
import {InspireService} from '../../genproto/ts/inspire/inspire_service_pb';

const transport = createConnectTransport({baseUrl: window.location.origin});
export const inspireClient = createClient(InspireService, transport);
```

See [laravel-go-grpc-sample](https://github.com/uthereal/laravel-go-grpc-sample) for a complete working application with Vite and Alpine.js.

## Testing

```bash
task fmt
task vet
task test
```

## Security

If you discover a security vulnerability, report it privately through [GitHub's private vulnerability reporting](https://github.com/uthereal/laravel-go-grpc/security/advisories/new).

## License

`laravel-go-grpc` is open-sourced software licensed under the [MIT license](LICENSE).
