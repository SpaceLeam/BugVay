# Sentinel Journal 🛡️

## 2025-05-15 - Missing API Rate Limiting
**Vulnerability:** The API lacked rate limiting middleware, leaving it vulnerable to Denial of Service (DoS) attacks and brute force attempts.
**Learning:** Even internal or MVP APIs should have basic rate limiting to prevent resource exhaustion and abuse.
**Prevention:** Implemented an in-memory token bucket rate limiter (using `golang.org/x/time/rate`) applied globally to all API routes.
