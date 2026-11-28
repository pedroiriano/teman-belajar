# Keycloak

Realm/client configuration for `teman-belajar`.

The realm JSON owns the three interactive OIDC clients and ten canonical
product roles. The idempotent reconciliation script exclusively owns
`teman-belajar-admin-management`, including its configured secret and the
least-privilege service-account roles `manage-users`, `query-users`, and
`view-users`, and read-only `view-realm`. Run it only through the governed Docker wrapper action `sso`;
never print client secrets or access tokens.

Account security uses the copied `teman-belajar-browser-security` flow, OTP/WebAuthn alternatives, and the configured public hostname as RP ID. It does not require MFA or email verification globally. SMTP values remain private realm configuration.
