## 2024-05-23 - [Missing Rate Limiting]
**Vulnerability:** The API lacked rate limiting middleware, exposing it to potential Denial of Service (DoS) attacks and resource exhaustion from abusive clients.
**Learning:** Even internal APIs or those in early development stages should have basic rate limiting to prevent accidental or malicious flooding. `golang.org/x/time/rate` provides a robust and standard way to implement this in Go.
**Prevention:** Always include a global rate limiter middleware in the router setup. For more granular control, apply specific limiters to sensitive routes (e.g., login, file uploads).
