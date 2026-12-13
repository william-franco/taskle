# Changelog

## 2026-12-13

- Initial Go backend ported from `TaskleBackend` (.NET): tasks CRUD and JWT auth.
- Added last-write-wins offline sync via `clientUpdatedAt`, as in the .NET version.
- Added unit and E2E tests, Swagger (development only), CORS, Docker, compose and CI.
- Commit: :building_construction: Added Go backend for taskle.

- Added root workflow `go_backend_ci.yml` (test, swagger, docker/smoke) with path filters on the Go backend directory.
- Removed the unused nested `.github/workflows` under the backend folder (GitHub Actions only loads repo-root workflows).
- Commit: :construction_worker: Split Flutter and Go backend CI workflows.

- Swagger CI job uses `go mod download` and `go run swag` so `swag init` works on GitHub Actions runners.
- Commit: :construction_worker: Fix Go backend swagger CI job.

