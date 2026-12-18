# Unit 16 · Cloud-Native Go: practice

> Notes: [NOTES.md](NOTES.md) · Setup: Docker running; `kind`, `kubectl`, `ko`, `golangci-lint`,
> `govulncheck` and `controller-gen` are installed. Third-party modules: run `go get` from the workbook root
> (`github.com/prometheus/client_golang`, `go.opentelemetry.io/otel`, `go.opentelemetry.io/otel/sdk`,
> `go.opentelemetry.io/otel/exporters/stdout/stdouttrace`,
> `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp`, `github.com/spf13/cobra`,
> `sigs.k8s.io/controller-runtime`).

A kind cluster: `kind create cluster --name go7`, and `kind delete cluster --name go7` when you're done
for the day. It uses about 1.5 GB of RAM. Every task here builds on one small service, so do them in order.

The three drills need only Go; the lab and the homework need Docker and the cluster. Before those, check
the layers from the bottom up: `docker ps` answers, `kind get clusters` lists `go7`, and
`kubectl get nodes` shows its node `Ready`. After every Go change, run `go vet` and `go test -race` on
the task. After every image change, rebuild and load it again with `--name go7` (the notes' examples
use a cluster called `dev`), then either give the image a new tag or run `kubectl rollout restart`:
loading a new image under the same tag changes nothing in the Deployment, so no pod restarts. A score
under 7 comes with a short "Fix next" list: fix those points, save, and the task is marked again.

## 1. Predict → `answers.md`

Each item is a default you'd otherwise find out about in production: what's missing from the image, how
the runtime sizes itself, what the linker and the libraries do on their own. Write your prediction
first, then what actually happened.

- **P1.** An image is built `FROM gcr.io/distroless/static-debian12:nonroot`. You run `docker exec -it <ctr> sh`. What happens?
- **P2.** A program prints `runtime.GOMAXPROCS(0)` on Go 1.27. On a machine with 4 CPUs, what does it print under `docker run --cpus=0.5`, `--cpus=1.5` and `--cpus=3`?
- **P3.** `const version = "dev"` and `var commit = "none"`; `main` prints both. You run `go run -ldflags "-X main.version=v2 -X main.commit=abc123" .`. What prints, and is there an error?
- **P4.** You call `promauto.NewCounter` twice with the same `Name`. What happens on the second call?
- **P5.** A Cobra command has `Args: cobra.ExactArgs(1)` and `SilenceUsage: true`. You pass two arguments. What does it print, and what is the exit status?
- **P6.** With `GOMEMLIMIT=60MiB`, what does `debug.SetMemoryLimit(-1)` return?

## 2. Break it → `_break/<name>/`

The last two of these happen only inside a cluster, and the cluster reports them as pod events and
restart counts rather than as errors in your terminal; causing them on purpose teaches you where to
look when they happen by accident.

| Name | Make this happen |
|------|------------------|
| `counter-decrease` | `counter.Add(-1)` on a Prometheus counter (run time) |
| `duplicate-metric` | Register two collectors with the same metric name (run time) |
| `cobra-args` | Call a command declared `cobra.ExactArgs(1)` with no arguments |
| `nonroot-name` | Deploy an image whose `USER` is `nonroot` (a name) with `runAsNonRoot: true`; paste the pod event from `kubectl get events` |
| `bad-liveness` | Point the liveness probe at a path that returns 404; paste the event and the `RESTARTS` count after a minute |

`nonroot-name` and `bad-liveness` are a `Dockerfile` plus a manifest, not a `main.go`.

## 3. Build (marked)

### d1-health-svc: a service that shuts down properly

Folder: `16-cloud-native/d1-health-svc/`

An HTTP service with:
- `GET /hello/{name}` → `<GREETING>, <name>`. `GREETING` comes from the environment (default `hello`).
- `GET /healthz` → `200 ok` always. `GET /readyz` → `200 ready` once serving, and `503` while starting or draining.
- On `SIGTERM` or Ctrl-C: readiness turns 503, it waits `DRAIN` (default `5s`, parsed with `time.ParseDuration`),
  then `Shutdown` with a 10-second timeout. It logs `listening`, `draining` and `stopped` with `slog`.
- Logic in `run() error`; `main` only calls it and exits with status 1 on error.

**Done when:**
- [ ] `main_test.go` uses `httptest` to check `/hello/Ada`, `/healthz`, and `/readyz` both before and after the ready flag is set.
- [ ] A test (or a documented manual run in a comment) shows `/readyz` returning 503 during the drain.
- [ ] Config comes from env vars with defaults, and a bad `DRAIN` falls back to the default with a warning log.
- [ ] `http.Server` sets `ReadHeaderTimeout`.
- [ ] `gofmt`, `go vet`, `staticcheck` clean; `go test -race` passes.

**Explain:** Why fail readiness and wait before calling `Shutdown`, instead of calling it as soon as `SIGTERM` arrives?

**If you get stuck:** section 2 of the notes (Graceful shutdown) has the order of the steps, and unit
13 has the `run()` shape. Keep the ready flag in an `atomic.Bool` that the `/readyz` handler reads, so a
test can flip it without starting a real server. To watch the drain by hand, run the program, send
`kill -TERM <pid>` from a second terminal, and `curl` `/readyz` while it waits.

### d2-red-metrics: RED metrics middleware

Folder: `16-cloud-native/d2-red-metrics/` (a package `metrics` plus a small `main.go` demo, or put it in d1 and say so)

`func Middleware(next http.Handler) http.Handler` records, for every request:
- `http_requests_total{method, route, code}`, where `route` is the ServeMux *pattern* (`r.Pattern`, e.g. `GET /hello/{name}`), never the raw path;
- `http_request_duration_seconds{method, route}` as a histogram.

To capture the status code, wrap the `ResponseWriter` in a small struct that records `WriteHeader`.

**Done when:**
- [ ] A test sends three requests (two 200s, one 404) through the middleware with a *fresh* `prometheus.NewRegistry()` and checks the counts with `testutil.ToFloat64` or `testutil.CollectAndCount`.
- [ ] Routes like `/hello/1` and `/hello/2` produce *one* series, not two (cardinality).
- [ ] Requests that don't match any pattern get a fixed route label such as `unmatched`.
- [ ] Metrics are registered on a registry you pass in, not on the global default (so tests don't collide).

**Explain:** Why must `route` be the pattern and not `r.URL.Path`? What happens to Prometheus if you use the path?

**If you get stuck:** section 3 of the notes covers names, labels and cardinality. Two traps: when the
middleware wraps the whole mux, `r.Pattern` is still empty before `next.ServeHTTP` runs, so read it
afterwards; and a handler that only calls `Write` never calls `WriteHeader`, so start your recorded
code at 200 rather than 0.

### d3-hctl: a Cobra CLI with tests

Folder: `16-cloud-native/d3-hctl/`

`hctl check URL...` calls `GET URL/readyz` on each service, prints one aligned line per URL
(`200 OK` or `down`), and exits with status 1 if any isn't ready. Flag: `-t/--timeout` (default `2s`).
Add `hctl version`, which prints the version stamped with `-ldflags "-X main.version=…"` (default `dev`).

```
$ go run ./16-cloud-native/d3-hctl check -t 500ms http://127.0.0.1:8080 http://127.0.0.1:8099
http://127.0.0.1:8080        200 OK
http://127.0.0.1:8099        down
Error: 1 of 2 not ready
```

**Done when:**
- [ ] The commands are built by a function (`newRootCmd()`), and tests drive them with `SetArgs` and `SetOut` against `httptest` servers (one ready, one 503, one closed).
- [ ] No arguments gives `Error: requires at least 1 arg(s), only received 0`, and a run-time failure does *not* print the usage text.
- [ ] `go build -ldflags "-X main.version=v0.3.0"`, then `./hctl version`, prints `v0.3.0`.
- [ ] Clean tooling; tests pass.

**Explain:** Why write to `cmd.OutOrStdout()` instead of `os.Stdout`?

**If you get stuck:** section 4 of the notes (CLIs with Cobra) has the command shape and the calls a
test needs. Build a fresh root command in every test with `newRootCmd()`: flags parsed by one test stay
set on a shared command. For the "closed" service, start an `httptest` server and close it before the
check runs; its URL then refuses connections.

### lab12-ship: Containers, Observability and CI (GO7 Lab 12)

Folder: `16-cloud-native/lab12-ship/`. Copy d1 and d2 into one service here (`cmd/hello/`, plus `internal/` if you like).
Keep a `LAB.md` with each command you ran and its real output (trimmed).

**Stage A: image.**
- [ ] A multi-stage `Dockerfile` with `CGO_ENABLED=0`, `-trimpath`, version stamped from a build arg, a distroless base, and `USER 65532:65532`.
- [ ] A `.dockerignore`. `LAB.md` shows `docker images` with the size (aim for under 25 MB) and the failed `docker exec … sh`.
- [ ] Go's module download is cached: change one `.go` file, rebuild, and show the `go mod download` layer marked `CACHED`.

**Stage B: compose and observability.**
- [ ] `compose.yaml` runs the service and Prometheus, which scrapes `/metrics`. `LAB.md` shows a PromQL query for request rate, `rate(http_requests_total[1m])`, with a non-empty result.
- [ ] Tracing: one `TracerProvider` (stdout exporter is fine; Jaeger `jaegertracing/jaeger` with OTLP is the stretch), the server wrapped in `otelhttp.NewHandler`, and one custom span with an attribute. `LAB.md` shows one exported span.
- [ ] `/debug/pprof/` is served on a second, admin-only port (`:6060`), not on the public mux.

**Stage C: Kubernetes (kind).**
- [ ] `k8s/` holds a ConfigMap (`GREETING`, `DRAIN`), a Secret mounted as a file and read at startup (log its *length*, never its value), a Deployment (2 replicas, requests and limits, liveness and readiness probes, the `securityContext` from the notes) and a Service.
- [ ] `GOMEMLIMIT` is set from `limits.memory` with `resourceFieldRef`, and the service logs `GOMAXPROCS` and the memory limit at startup.
- [ ] `kubectl rollout restart deploy/hello` while a loop calls the Service every 100 ms (from a busybox pod) shows zero failed requests. Paste the counts.

**Stage D: CI.**
- [ ] `.github/workflows/ci.yml` runs vet, `go test -race -cover`, golangci-lint (pinned version) and govulncheck on push, and builds the image on `v*` tags. It doesn't have to run here, but it must parse: `python3 -c "import yaml,sys; yaml.safe_load(open(sys.argv[1]))" .github/workflows/ci.yml`.
- [ ] `.golangci.yml` (`version: "2"`) enables at least `errcheck`, `revive`, `errorlint` and `gosec`, and `golangci-lint run ./16-cloud-native/lab12-ship/...` is clean. Fix the findings; don't disable them.
- [ ] `LAB.md` shows `govulncheck` output and says what you'd do about each finding.

**Explain** (in `LAB.md`): Trace one request from `curl` to log line: which component did what (Service, kube-proxy/endpoints, readiness, your handler, the metric, the span)?

**If you get stuck:** take the stages in order and finish each before starting the next; sections 1 to
4 of the notes match stages A to D, and `LAB.md` is far easier to write as you go. In stage C, when a pod
isn't `Running` with `1/1` ready, work down the notes' If you get stuck table: `kubectl describe pod`
first, then `kubectl logs`. The zero-failures rollout rests on d1's shutdown order and on a grace period
longer than the drain plus the shutdown timeout.

### hw6-k8s-tooling: Kubernetes Tooling (GO7 HW 6)

Folder: `16-cloud-native/hw6-k8s-tooling/` with `cmd/kstat/`, `cmd/reloader/` and `internal/...` packages.

**Part A: `kstat`, a read-only cluster report (client-go + Cobra).**

```
$ go run ./16-cloud-native/hw6-k8s-tooling/cmd/kstat unhealthy
NAMESPACE   DEPLOYMENT   READY   WANT
shop        web          1       2
```

- [ ] `kstat unhealthy [-n namespace]` lists Deployments whose ready replicas are below `spec.replicas`, sorted by namespace then name. It exits with status 1 if there are any.
- [ ] It loads the kubeconfig the way `kubectl` does (`clientcmd.NewNonInteractiveDeferredLoadingClientConfig`) and honours `--context`.
- [ ] The logic takes a `kubernetes.Interface`, and tests use `k8s.io/client-go/kubernetes/fake.NewClientset(...)` with at least four Deployments (healthy, unhealthy, `replicas: nil`, another namespace).

**Part B: `reloader`, a controller (controller-runtime).**

When a ConfigMap labelled `reload.example.com/deployment: <name>` changes, write a hash of its data to the
named Deployment's pod-template annotation `reload.example.com/config-hash`, so the Deployment rolls.

- [ ] `Reconcile` is level-triggered and idempotent. A second call with no changes makes no API write (assert it with the fake client: the Deployment's `ResourceVersion` doesn't change).
- [ ] The hash doesn't depend on map order (sort the keys).
- [ ] Tests with `sigs.k8s.io/controller-runtime/pkg/client/fake` cover: missing label, missing Deployment, first reconcile, no-op second reconcile, data change.
- [ ] RBAC markers (`// +kubebuilder:rbac:...`) above `Reconcile`, and `controller-gen rbac:roleName=reloader paths=./16-cloud-native/hw6-k8s-tooling/... output:rbac:dir=16-cloud-native/hw6-k8s-tooling/config` generates a ClusterRole. Add the ServiceAccount and binding yourself.
- [ ] Deployed in kind: build with `KO_DOCKER_REPO=kind.local KIND_CLUSTER_NAME=go7 ko build -B ./16-cloud-native/hw6-k8s-tooling/cmd/reloader`, run it as a Deployment with that ServiceAccount, patch lab12's ConfigMap, and show the rollout in `NOTES-HW6.md`.

**Stretch (optional):** scaffold a `Greeter` CRD with Kubebuilder (`spec.message`, `spec.replicas`) whose controller owns a Deployment and reports `status.readyReplicas`, tested with envtest.

**Explain** (in `NOTES-HW6.md`): Your reconciler is triggered twice for one ConfigMap edit, and once more an hour later with no edit at all. Why is that fine, and what in your code makes it fine?

**If you get stuck:** in Part A, `spec.replicas` is a pointer and nil means 1; the fake clientset
doesn't fill in defaults, so the `replicas: nil` case panics if you dereference it unchecked. Test the
logic against the fake before you write any Cobra code. For Part B, section 5 of the notes has a
reconciler that does most of this job; the work is in the tests and the deployment. If the controller's
logs say its service account is forbidden from listing or watching something, the RBAC markers, the
generated ClusterRole or your binding is missing that resource.
