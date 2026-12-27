# opsx example app

A small web app for trying what [opsx](https://github.com/victorekeleme/opsx) does: it builds, tests, publishes an image, deploys with a blue-green rollout, verifies and rolls back. The page says something and shows which version and pod answered, and it can be made slow, unhealthy or failing on purpose.

| Path | What it answers |
|---|---|
| `/` | The page: a message on a coloured background, the version and the pod. |
| `/healthz` | Liveness: `200 ok`, or `500` when `BROKEN=true`. |
| `/readyz` | Readiness: `503` until `STARTUP_DELAY_SECONDS` have passed, then like `/healthz`. |
| `/api/info` | `{"message", "color", "version", "pod"}` as JSON. |
| `/metrics` | `hello_requests_total` and `hello_errors_total`, for a rollout's checks. |

Settings (environment variables, or the chart's values): `MESSAGE`, `COLOR`, `BROKEN`, `ERROR_RATE_PERCENT` (the share of `/` requests that fail), `STARTUP_DELAY_SECONDS`, `PORT`. The version is the commit the image was built from.

## Run it

```sh
go test ./...
docker build -t hello --build-arg OPSX_GIT_COMMIT=$(git rev-parse HEAD) .
docker run --rm -p 8080:8080 -e MESSAGE="Hello" hello
```

## Use it with opsx

`opsx/` holds three definitions. Replace `registry.example.com/opsx-example-app` in `build.yaml` with a registry opsx can push to and the cluster can pull from, and `github.com/victorekeleme/opsx-example-app` if you fork it. opsx needs a git connection for the host (read access is enough) and a registry connection.

```sh
opsx apply -f opsx/build.yaml -f opsx/test.yaml -f opsx/app.yaml
```

- `build.yaml`: tests the code (format, vet, unit tests), then builds and pushes the image tagged with the commit, with the layer cache on.
- `test.yaml`: a smoke Test of a running copy.
- `app.yaml`: deploys `chart/hello`, follows the Build's image, and rolls out each new version as a blue-green with verification and automatic rollback.

## Things to try

1. **A normal release.** Push a change, or change `message` in the App's values. The Build runs, the App rolls the new image out: green starts beside blue, the smoke Test runs against green, and traffic switches when you promote.
2. **Abort.** Start a rollout and abort it before promoting: green goes away and nothing changed for users.
3. **A bad release.** Set `broken: true` in the App's values. Green fails its checks, the rollout stops before the switch and, with `auto_rollback`, the last good version stays.
4. **A slow start.** Set `startupDelaySeconds: 40`. Green isn't ready for 40 seconds and the rollout waits for it.
5. **A flaky release.** Set `errorRatePercent: 30` and add a Prometheus check on `hello_errors_total`; the rollout aborts when the check fails.
6. **Colours.** Use a different `color` per release, so the page shows at a glance which side answered.

## Seeing it in a browser

The chart's `ingress` values (`enabled`, `className`, `host`, `tlsSecretName`, `annotations`) publish the app. Set `previewHost` too and the new version of a blue-green rollout answers there before you promote it, while `host` still shows the old one.

## Layout

```
main.go, main_test.go   the app and its tests
Dockerfile              multi-stage, runs as a non-root user
chart/hello/            the Helm chart (Deployment and Service named after the release)
opsx/                   the Build, Test and App definitions
```

MIT licensed.
