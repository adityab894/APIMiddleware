# Building API Middleware from Scratch in Go
**6:40 • Screen recording and optional face camera • Go 1.22+**

Read only the quoted paragraphs. Use the code blocks as your copy sheet. Record each section separately. Aim for about 130 words per minute and leave the remaining seconds for pointing and pauses. Record the opening shot last.

## Before recording

1. Open the existing API MIDDLEWARE folder in VS Code. Open flow.html in a browser and press F11. Keep this guide on another screen or a phone. Close private tabs and silence notifications.
2. Set your recorder to 1920 × 1080 at 30 fps. Capture the display so the diagram and editor both appear. Select your microphone. Record and replay ten seconds to check sound and text size. Use 20–22 px editor and terminal fonts. Hide the sidebar with Ctrl+B.
3. Stop any previous demo server with Ctrl+C. In PowerShell at the original project root, run these lines once per take. They create a new empty folder under the ignored .tools directory and put the local Go SDK on this terminal’s PATH. Keep this terminal open. The completed project stays intact.

```powershell
$env:Path = "$PWD\.tools\go\bin;$env:Path"
$take = New-Item -ItemType Directory -Path ".tools\take-$(Get-Date -Format yyyyMMdd-HHmmss)"
Set-Location $take
go version
Clear-Host
```

4. Open the new folder in the editor using File → Add Folder to Workspace, or open files from that folder with Ctrl+O after creating them below. Keep the original PowerShell session for Go commands. Open a second terminal for curl. Its directory does not matter. Use short terminal prompts if the path is distracting, with `function prompt { "PS> " }` in each session.
5. For an easy edit, capture the screen first and record the narration over it. Paste the longer blocks from this guide. Cut silent typing, compilation and window switching. Keep the actual HTTP responses on screen. The original record.cmd launches the completed API, so leave it stopped while building this copy.

## 0:00–0:25 · Open with the mystery

**Show** the finished server running in the top terminal. In the lower terminal run the following command. Record this clip after the demo, then place it first.

```powershell
curl.exe -i http://127.0.0.1:8080/orders
```

**Point** to 401, X-Request-Id and the matching log entry.

> This request failed because I left out the API key. But look at the server log. We already know which request failed and how long it took, even though the orders handler never ran. How did we get that information? Let’s build it from scratch using Go’s standard library.

## 0:25–0:55 · Draw the route

**Show** flow.html full screen. Move the pointer from Request ID to Logger to ServeMux. Trace health, then the two orders outcomes.

> Imagine we’re building an online store. A monitoring tool needs to check that our API is up. A warehouse app needs to read orders. Only the warehouse app needs a key. Both requests get an ID and go through the logger. Then the router decides where they go. If the key check fails, the request stops there, and control goes back to the logger.

## 0:55–1:45 · Start with two public handlers

**Type** in the first terminal, inside the empty take folder.

```powershell
go mod init example.com/middleware\nNew-Item -ItemType File main.go
'package main' | Set-Content middleware.go
'package main' | Set-Content main_test.go
```

**Paste** this into main.go. Save. Hold on newAPI and the two handler functions. The key is loaded now but only enforced later. The other files contain only a package declaration for now.

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	key := os.Getenv("DEMO_API_KEY")
	if key == "" {
		log.Fatal("Set DEMO_API_KEY before starting the server")
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           newAPI(key),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Orders API listening at http://" + server.Addr)
	log.Fatal(server.ListenAndServe())
}

func newAPI(key string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /orders", orders)

	return mux
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func orders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, []map[string]string{
		{"id": "ORD-101", "status": "shipped"},
		{"id": "ORD-102", "status": "processing"},
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writing response: %v", err)
	}
}
```

> I’ll start with a new Go module. We only need the standard library. Here’s the small server we’ll use for the demo. It listens locally on port 8080 and reads a demo key from the environment.
>
> I’m registering two GET routes with ServeMux. Health returns a simple status, and orders returns two sample records. Both handlers use the same helper to write JSON. Right now, both routes are public. Let’s see that before we change anything.

**Run** in terminal one. Cut the build delay.

```powershell
$env:DEMO_API_KEY = "local-demo-key"
go run .
```

**Run** in terminal two. Highlight 200 and ORD-101. Stop the server in terminal one with Ctrl+C.

```powershell
curl.exe -i http://127.0.0.1:8080/orders
```

> There’s the problem. I didn’t send a key, and I can still read the orders.

## 1:45–2:35 · Give every request an ID

**Replace** the placeholder in middleware.go with this block. The imports include packages used in the next two steps. If your editor removes unused imports, restore this import block after adding all three functions. Save the final file before testing.

```go
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type requestIDKey struct{}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var bytes [8]byte
		if _, err := rand.Read(bytes[:]); err != nil {
			http.Error(w, "cannot create request ID", http.StatusInternalServerError)
			return
		}
		id := hex.EncodeToString(bytes[:])
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

**Point** to the signature, the response header, then the last line. Say “next dot Serve HTTP” aloud.

> The pattern to remember is right here in the function signature. We take an HTTP handler called next and return another HTTP handler. That lets us put code around whatever next does.
>
> Here I’m generating eight random bytes and encoding them as a short hexadecimal ID. We use that same ID in two places. The response header gives the client a reference to share when something goes wrong. The request context makes it available to the logger.
>
> Finally, next dot Serve HTTP passes the request along with that updated context.

## 2:35–3:25 · Log the result

**Append** this helper to middleware.go. Show WriteHeader for a few seconds. Skip typing the helper on camera.

```go
// Track the first final status, including the implicit 200 from Write.
type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	if code >= 200 || code == http.StatusSwitchingProtocols {
		w.status, w.wroteHeader = code, true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}
```

**Append** the logger. Pause on the blank lines around next.ServeHTTP. Point above the call, then below it.

```go
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		response := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(response, r)

		slog.Info("request",
			"id", r.Context().Value(requestIDKey{}),
			"method", r.Method, "path", r.URL.Path,
			"status", response.status, "duration", time.Since(start))
	})
}
```

> We want the log to include the final status. Go’s response writer lets a handler set that status, but it doesn’t give us a getter. This little wrapper remembers the first final status and forwards it to the original writer. If the handler just writes a body, we record the default 200.
>
> Now watch the order here. We start a timer, call the next handler, and wait for it to return. Then we use slog to record the request ID, method, path, status and elapsed time. That last part runs even when the key check rejects a request.

## 3:25–4:10 · Protect orders

**Append** this final block to middleware.go. Highlight the early return. Then point at the last call to next.

```go
func requireAPIKey(key string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys := r.Header.Values("X-API-Key")
		if len(keys) != 1 || key == "" ||
			subtle.ConstantTimeCompare([]byte(keys[0]), []byte(key)) != 1 {
			w.Header().Set("WWW-Authenticate", `ApiKey realm="orders"`)
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "missing or invalid API key",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

> Here’s where we decide whether the orders handler gets to run. We read the X-API-Key header and require exactly one value. We compare it with the configured key. If it’s missing or incorrect, we write a 401 and a short JSON error.
>
> This return is the most important line in the function. Writing a response doesn’t stop Go from running the rest of the code. If we left out the return, we could send an error and still append private order data to it. Only the successful path should reach next.

## 4:10–4:45 · Wire it together

**Type live** in main.go. Replace the old orders registration with this line.

```go
mux.Handle("GET /orders", requireAPIKey(key, http.HandlerFunc(orders)))
```

**Replace** `return mux` with this line.

```go
return requestID(logging(mux))
```

**Check** that newAPI now looks like this. Do not add a second copy.

```go
func newAPI(key string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /orders", requireAPIKey(key, http.HandlerFunc(orders)))

	return requestID(logging(mux))
}
```

> I’ll use HandlerFunc to turn orders into a handler we can wrap. The key check goes directly around orders, so health stays public. Logging wraps the entire router, and request ID wraps logging.
>
> Read that last line from the outside in. The ID is created first, the logger starts next, and then the router picks a handler. That order is why the logger can see the ID.

## 4:45–5:55 · Run the three requests

**Save all files.** In terminal one, run the commands below. Keep the server log visible. Use terminal two for each curl command. The key shown here is disposable.

```powershell
$env:DEMO_API_KEY = "local-demo-key"
go run .
```

**4:45–5:05** · Highlight 200 and the JSON body.

```powershell
curl.exe -i http://127.0.0.1:8080/health
```

> Let’s start the updated server. I’m using curl with dash i so we can see the response headers. Health still returns 200 without a key. There’s the new request ID.

**5:05–5:30** · Highlight 401, then select the last four characters of the ID in the response and point at the same characters in the log.

```powershell
curl.exe -i http://127.0.0.1:8080/orders
```

> Here’s the same orders request that worked at the beginning. Now we get a 401 and an error message. Look at the last four characters of this ID. There they are in the server log, right beside the path and status. We can trace the rejected request without logging the key.

**5:30–5:55** · Show the header in the command before pressing Enter. Hold on both order IDs.

```powershell
curl.exe -i -H "X-API-Key: local-demo-key" http://127.0.0.1:8080/orders
```

> I’ll keep the method and URL exactly the same and add one header. This time we get 200 OK. Order 101 has shipped, and 102 is processing. The orders handler hasn’t changed at all. What changed is which requests can reach it.

## 5:55–6:20 · Prove the handler was skipped

**Paste** this into main_test.go, replacing any placeholder. Save. Stop the server in terminal one with Ctrl+C and run the test. Cut the compilation wait. Highlight t.Fatal and PASS.

```go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRejectedRequestStopsBeforeHandler(t *testing.T) {
	orders := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("orders handler ran without a valid key")
	})
	w := httptest.NewRecorder()
	requireAPIKey("demo", orders).ServeHTTP(w, httptest.NewRequest("GET", "/orders", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", w.Code)
	}
}
```

```powershell
go test -v .
```

> A 401 tells us what the client received. How do we prove the orders handler never ran? This test uses a stand-in handler that fails the test immediately if it’s called. We send a request without a key and check for a 401. It passes, so both conditions hold.

## 6:20–6:40 · Close

**Show** newAPI again or switch to face camera. Hold the final frame for two seconds.

> If we add a shipments route tomorrow, it automatically gets a request ID and logging. If it needs protection, we can reuse our key check. That’s the rule I use for middleware. Wrap the router for shared behavior, and wrap individual handlers for route-specific checks.

**After the take** restart the server, record the opening clip, then stop it with Ctrl+C. Put the opening clip first. Trim the pauses and export at 1080p.
