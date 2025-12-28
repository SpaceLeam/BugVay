## 2024-05-23 - Critical: Unsecured API Endpoints
**Vulnerability:** The entire `/api/v1` group was exposed without any authentication, allowing unauthorized access to sensitive operations (programs, assets, scans).
**Learning:** Middleware in Gin must be explicitly applied to route groups. Simply grouping routes does not inherit protection unless `.Use()` is called. The absence of a "default deny" posture meant routes were public by default.
**Prevention:**
1. Implement a `AuthMiddleware` that fails securely (returns 500) if not configured.
2. Enforce authentication at the top-level route group (`v1.Use(auth)`).
3. Validate presence of critical security configuration (AUTH_TOKEN) at startup and fail fast if missing.
