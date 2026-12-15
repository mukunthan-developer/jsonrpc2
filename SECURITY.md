# Security Policy

Please report vulnerabilities privately through the repository's GitHub Security Advisories rather than disclosing them in public issues.

Operational guidance:
- Put the HTTP handler behind TLS in production.
- Apply authentication and authorization middleware.
- Keep request and batch limits enabled.
- Apply rate limits at the edge or in middleware.
- Do not return secrets or internal error details from application handlers.
