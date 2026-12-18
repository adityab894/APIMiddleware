# Building API Middleware from Scratch in Go

A 6½-minute walkthrough of a small orders API using only the Go standard library. All orders are fictional. The server listens on the local machine only.

## Rehearse on Windows

1. Open PowerShell in this folder and run `.\record.cmd`. It sets a demo key, runs tests and starts the API. Wait for “Orders API listening”. Keep this terminal visible for logs.
2. In a second PowerShell terminal run `.\demo.cmd`. Press a key to advance between requests. For manual typing, use the commands below.
3. Open [flow.html](flow.html) in a browser and press F11 for the diagram. Keep [the timed script](SCRIPT.md) on a second screen.
4. Stop the server with Ctrl+C. The launcher starts the API only. Use your screen recorder for capture.

## Manual commands

The launcher uses the local SDK in `.tools` when available. On another machine, install Go 1.22 or newer. To use the local SDK manually in PowerShell, run `$env:Path = "$PWD\.tools\go\bin;$env:Path"`.

```powershell
go test -v .
$env:DEMO_API_KEY = "local-demo-key"
go run .
```

In terminal two, run one command at a time.

```powershell
curl.exe -i http://127.0.0.1:8080/health
curl.exe -i http://127.0.0.1:8080/orders
curl.exe -i -H "X-API-Key: local-demo-key" http://127.0.0.1:8080/orders
```

| Request | Expected result |
| --- | --- |
| Health check | 200 with `{"status":"ok"}` |
| Orders without a key or with a wrong key | 401 with a JSON error |
| Orders with the demo key | 200 with ORD-101 and ORD-102 |

Match the response header `X-Request-Id` to the log field `id`. Very fast requests can show `duration=0s` on Windows.

## Build it in order

For a fresh copy in an empty folder, run `go mod init example.com/middleware`. This project already contains go.mod.

1. Start with [main.go](main.go). Write the JSON helper and both handlers. In `newAPI`, temporarily use `mux.HandleFunc("GET /orders", orders)` and `return mux`. Both routes are public at this point. Keep the server local.
2. Add `requestIDKey`, `requestID`, `logging` and `statusWriter` from [middleware.go](middleware.go). Change the return to `requestID(logging(mux))`. Restart and compare the response ID with the log.
3. Add `requireAPIKey` and replace the orders registration with the final line in `newAPI`. Restart. Run the three requests above.
4. Add [main_test.go](main_test.go) and run `go test -v .`. The tests use in-memory requests and require no running server.

The shared key is disposable and intended for this local lesson. Keep real credentials off camera. The response writer covers ordinary JSON handlers and does not implement optional streaming or connection hijacking interfaces.
