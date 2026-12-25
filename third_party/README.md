# Third-party code

## go-ebiten-mcp

A copy of [bstkhq/go-ebiten-mcp](https://github.com/bstkhq/go-ebiten-mcp) v0.3.2 (MIT, see its `LICENSE`), patched so that touch, mouse and key input work on Ebitengine v2.10.7. The root `go.mod` points to it with a `replace` line.

Changes from v0.3.2:

- `internal/hook/hook.go`: stamp injected input with the current tick. Since Ebitengine v2.10, `InputTime` returns the next tick during `Update`, so the game never saw an injected press or release as new.
- `internal/hook/hook.go`, `injector.go`: touch positions are `float64`, matching Ebitengine v2.10. The copied input struct also has its two new lock-key fields.
- `internal/upstream/upstream.go`, `go.mod`, `go.sum`, `README.md`: now pinned to Ebitengine v2.10.7.
- `.github` is left out.

Before upgrading Ebitengine, run `go test ./internal/upstream ./internal/hook` in `go-ebiten-mcp`. It fails if the input struct has changed. The hook tests open a window.

Once upstream supports this Ebitengine version, delete the copy and the `replace` line.
