# Sentinel's Journal

## 2024-05-24 - Information Leakage in Error Responses
**Vulnerability:** API error middleware was exposing raw internal error messages (including potentially sensitive database errors) in the `details` field of 500 Internal Server Error responses.
**Learning:** The default error handling logic blindly passed `err.Error()` to the client for all unhandled errors, prioritizing debugging convenience over security.
**Prevention:** Remove sensitive details from production error responses. Log the full error on the server side instead of returning it to the client.
