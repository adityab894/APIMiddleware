# Building API Middleware from Scratch in Go

**Target 6:30.** Read the paragraphs aloud. Italics are screen directions. Use a large editor font, hide the sidebar and stack the two terminals vertically so the logs fit. Run `.\record.cmd` once before recording to warm the build cache. Leave it running.

## 0:00–0:35 · Open with a failed request

*Show the second terminal. Run the command below. Highlight 401, then the request ID.*

```powershell
curl.exe -i http://127.0.0.1:8080/orders
```

This request just failed. I didn’t send an API key, so the server returned a 401. But look at this header. I already have a request ID, and the server already knows how long the request took. The interesting part is that the orders handler never ran.

How can we get all that information about a request we rejected? Let’s build the answer in Go, using just the standard library.

## 0:35–1:15 · Follow the request

*Open flow.html full screen. Point to each box and trace both branches.*

Imagine we’re building a small store. A monitoring tool needs to check whether our service is up. A warehouse app needs to read orders. Only one of those clients needs a key.

Every request gets an ID first. Then the logger starts a timer, and Go’s router picks a route. Health goes straight to its handler. Orders has one extra step where we check the key.

Follow the bottom arrow. Even when that check fails, we still return through the logger. That’s how we captured the failure we just saw.

## 1:15–2:05 · Build the chain

*Show health and orders in main.go, then newAPI. Highlight the nested return expression. Switch to the signature of logging in middleware.go.*

Let’s start with two small functions. Health writes a JSON status. Orders returns two sample records. Both take a response writer and a request.

Here I’m registering the routes with Go’s ServeMux. I can use HandleFunc directly for health. For orders, I use http.HandlerFunc to turn the function into a handler that I can wrap.

Here’s the pattern behind middleware. It accepts a handler, which I’ll call next, and returns a handler. That means I can wrap the router with logging and then wrap that whole thing with request ID.

We build this expression from the inside out. When a request arrives, the outside function runs first.

## 2:05–3:10 · Connect a client response to a log

*Show requestID. Select the header and context lines together. Move to logging and pause on next.ServeHTTP. Briefly show statusWriter.*

First I generate eight random bytes and turn them into a short hexadecimal string. I put the same value in two places. The response header gives the client something to share when reporting a problem. The request context carries that value to the next handler.

Now watch this line in the logger. Everything above ServeHTTP runs on the way in. I save the start time and wrap the response writer. Then I call next and wait for it to finish.

Why wrap the writer? The handler can call WriteHeader with a status code, but the usual writer interface doesn’t give me a method to read that code back. So this small wrapper remembers the first final status and forwards it to the real writer.

When control comes back, slog records the ID, method, path, status and elapsed time. We can investigate a failed request without printing the key.

## 3:10–4:10 · Stop a request early

*Show requireAPIKey. Highlight return, then next.ServeHTTP. Switch to newAPI and select only the orders route.*

Now let’s protect the orders. I pass the expected key into this function when I set up the route. The server reads it from an environment variable at startup. For this recording I’m using a throwaway demo value.

On each request, I look for exactly one X-API-Key header and compare its value with the expected key. A missing or incorrect key gets the same JSON error.

The most important word here is return. Writing a 401 sends the status, but Go will keep executing the function unless we stop it. Without this return, we could accidentally append order data to an error response.

Only a successful check reaches next. And because this wrapper sits right here on orders, our monitoring tool can still call health without a key.

## 4:10–5:55 · Prove it live

*Bring up both terminals. Clear the client terminal. Run each command separately and pause for the response.*

```powershell
curl.exe -i http://127.0.0.1:8080/health
```

I’m using curl with dash i so we can see the headers as well as the body. Here’s our public health check. We get 200 OK and a tiny JSON response. Look at the last few characters of the request ID. You can find those same characters in the server log.

```powershell
curl.exe -i http://127.0.0.1:8080/orders
```

Now I’ll change just the path. There’s our 401 again. We have an error message, a new ID, and no orders. Find that ID in the log and you’ll see the path and the 401 together.

*Pause and highlight the matching values in both terminals.*

```powershell
curl.exe -i -H "X-API-Key: local-demo-key" http://127.0.0.1:8080/orders
```

Same URL, same method. This time I’ll add one header. Now we have a 200, and there are our orders. One has shipped and the other is still processing.

*Open TestRejectedRequestStopsBeforeHandler in main_test.go. Show the passing test output from startup.*

How do we prove the rejected request actually stopped? This test replaces the orders handler with a function that immediately fails the test if it runs. We send a request without a key and check for a 401. The test passed, so we’ve checked both the response and the behavior inside the server.

## 5:55–6:30 · Close

*Return to newAPI, then face camera.*

If we add a shipments endpoint tomorrow, it already gets a request ID and a log entry because both wrap the router. To protect it, we can reuse the same key check we used for orders.

That’s the design decision I’d take away from this example. Ask which requests need a behavior, then put the wrapper where those requests pass through it. Try adding that shipments route yourself and see if you can make the same three checks pass.
