## 2024-05-23 - Missing Authentication & Error Leaks
**Vulnerability:** The API endpoints (`/api/v1/...`) lack authentication middleware, and the error handler exposes raw error messages.
**Learning:** The application prioritizes functionality over security in its current state. The error handler blindly returns `err.Error()`, which can leak sensitive internal details.
**Prevention:**
1. Implement JWT or session-based authentication for all private routes.
2. Modify `ErrorHandler` to sanitize error messages for production environments, logging the raw error internally instead of sending it to the client.

## 2024-05-23 - Rate Limiting Middleware
**Vulnerability:** No rate limiting was present, leaving the API vulnerable to DoS and brute-force attacks.
**Learning:** `golang.org/x/time/rate` provides a robust token bucket implementation that is easy to integrate with Gin.
**Prevention:** Rate limiting middleware was added to the global router. Future improvements should consider a distributed rate limiter (e.g., Redis-based) if the application scales horizontally.
