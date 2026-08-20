# Trail Steward

Trail Steward is a small HTTP service for coordinating public trail observations, ranger inspections, and safety advisories for a regional park network. It keeps operational state in memory so a deployment can run without external services.

## Capabilities

- Rangers can register trail conditions reported by visitors and staff.
- Coordinators can review observations and schedule an inspection with a checklist.
- Completed inspections can drive a safety advisory for a trail.
- A summary endpoint combines the current trail, open observations, recent inspections, and active advisories.

## Run and test

```bash
go build ./...
go test ./...
go run ./cmd/server
```

The service listens on `:18080`. `GET /healthz` is the health endpoint. The API is under `/v1`.
