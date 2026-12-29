# Security policy

## Supported versions

Security fixes go into the latest minor release. Container tags `:1` (latest
1.x) and `:1.N` move to the fixed release; pin a digest only if you also follow
releases.

## Reporting a vulnerability

Please **do not open a public issue**. Contact the
maintainers privately instead.
Include the version (`wowcal --version` or the image digest), the
configuration that matters (database, proxy) and steps to reproduce.

We aim to acknowledge reports within 3 working days and to ship a fix or
mitigation within 30 days for high-severity issues, crediting you in the
release notes unless you prefer otherwise.

## Scope

In scope: the `wowcal` binary and container image, the web app, the
example deployment files in `deploy/`. Especially interesting:

- authorization bypasses (role × ownership rules in `internal/authz`);
- anything beyond a run's type, destination, name and time reaching someone who
  isn't signed in (`/api/public/*`);
- ways to sign in, or stay signed in, without being in the guild's Discord;
- admin logins: guessing or resetting a password, or telling which usernames exist;
- importing characters into someone else's account;
- session, CSRF or OAuth flow weaknesses;
- the attachment pipeline: type confusion, files served so a browser executes
  them, decompression bombs, path traversal;
- `wowcal import` accepting a crafted archive that writes outside
  `DATA_DIR` or exhausts resources;
- theme uploads that inject CSS or script.

Out of scope: vulnerabilities in Discord, your reverse proxy or database server;
denial of service that needs a valid admin account; missing hardening on a
deployment that ignores the documented proxy/TLS setup.

## Verifying releases

Release images carry an SPDX SBOM and SLSA build provenance, stored in the
registry next to them. They aren't signed; pin the digest if you need to be
sure you always run the same image:

```sh
IMAGE=git.aeto.dev/aeto/wow-calendar:1
docker buildx imagetools inspect "$IMAGE" # shows the digest
docker buildx imagetools inspect "$IMAGE" --format '{{ json .Provenance }}'
docker buildx imagetools inspect "$IMAGE" --format '{{ json .SBOM }}'
```
