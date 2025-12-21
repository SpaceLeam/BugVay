## 2025-12-21 - Global Rate Limiting
**Vulnerability:** The API lacked rate limiting, making it susceptible to DoS and brute force attacks.
**Learning:**  provides a robust token bucket implementation that is easy to integrate with Gin.
**Prevention:** Global middleware now enforces IP-based rate limits (10 req/s, burst 20).
## 2025-12-21 - Global Rate Limiting
**Vulnerability:** The API lacked rate limiting, making it susceptible to DoS and brute force attacks.
**Learning:** golang.org/x/time/rate provides a robust token bucket implementation that is easy to integrate with Gin.
**Prevention:** Global middleware now enforces IP-based rate limits (10 req/s, burst 20).
