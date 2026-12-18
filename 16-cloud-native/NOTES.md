# Unit 16 · Cloud-Native Go

> After this unit you can package a Go service as a small, non-root container, run it on Kubernetes
> with probes and config, see it through metrics and traces, ship it from CI, give it a CLI, and
> write a controller that keeps a cluster in the state you want.

| | |
|-|-|
| **GO7 topics** | Containers: multi-stage builds, distroless, Compose · Kubernetes for Go services · Observability: OpenTelemetry and Prometheus · CI/CD, releases and CLIs with Cobra · Extending Kubernetes: writing an operator |
| **Practice** | [README.md](README.md): 3 drills, Lab 12, HW 6 |

All the code in this unit comes from one example service, `hello`, built and run on Go 1.27.1, Docker,
kind (Kubernetes v1.37) and controller-runtime v0.25. Its handlers are the ones from unit 13.

## Before you start

This unit takes the service shape from [unit 13](../13-production-apis/NOTES.md) (config from the
environment, slog, a `run()` function and graceful shutdown) and ships it. The handlers stay as they
are; what's new is everything around them. Contexts from unit 7 carry the trace spans in section 3, and
the table-driven tests from [unit 6](../06-testing/NOTES.md#1-testing) are how you'll test the CLI and
the controller.

The hard part is the number of tools: Docker, kind, kubectl, Prometheus, OpenTelemetry, GitHub Actions,
Cobra and controller-runtime, each with its own config format and its own error messages. Few of the
ideas are difficult on their own. What makes them hard is that a failure in one layer (an image the
cluster can't pull, a probe on the wrong port) shows up as a symptom in another. It's worth the effort,
because this is the work that turns code that runs on your laptop into a service other people can run.

A good way through:

1. Watch the ★ videos. If Kubernetes is new to you, watch TechWorld with Nana's introduction before the
   probes video.
2. Read one section at a time and run its example before moving on. Check Docker first (`docker ps`
   should answer without an error), then create a kind cluster and check that `kubectl get nodes` shows
   one node, `Ready`.
3. When something in the cluster fails, go from the outside in: `kubectl get pods`, then
   `kubectl describe pod <name>` (read the events at the bottom), then `kubectl logs <name>`. The If you
   get stuck table follows the same order.
4. Answer Check yourself without looking, then start the [practice](README.md). Delete the kind cluster
   when you stop for the day, since it holds on to memory while it runs.

## Watch

| | Video | Who | Length |
|-|-------|-----|--------|
| ★ | [Dockerfile for Golang (multi-stage build with distroless/scratch)](https://www.youtube.com/watch?v=2QMoLyfIJx8) | david hwang | 9:40 |
| ★ | [Kubernetes Crash Course for Absolute Beginners](https://www.youtube.com/watch?v=s_o8dwzRlu4) | TechWorld with Nana | 1:12:04 |
| ★ | [Kubernetes Health Checks: Liveness vs Readiness vs Startup Probe](https://www.youtube.com/watch?v=fqfieWP1jY4) | Anton Putra | 2:35 |
| ★ | [OpenTelemetry Golang Tutorial (Tracing in Grafana and Tempo)](https://www.youtube.com/watch?v=ZIN7H00ulQw) | Anton Putra | 12:40 |
| ★ | [Build Your First Kubernetes Operator with Kubebuilder and Go](https://www.youtube.com/watch?v=gs3_7u7tH_M) | KubeSkills | 20:46 |
| ★ | [Containers From Scratch](https://www.youtube.com/watch?v=8fi7uSYlOdc) | Liz Rice | 42:54 |
| | [Instrumenting a Go application for Prometheus](https://www.youtube.com/watch?v=gd_p4ZF284c) | Prometheus course | 18:25 |
| | [Cobra CLI Explained: Build Advanced CLI Apps](https://www.youtube.com/watch?v=WlStlWsEl70) | codeHeim | 8:28 |

## Read

- [Docker: multi-stage builds](https://docs.docker.com/build/building/multi-stage/): the pattern behind every Go image.
- [distroless](https://github.com/GoogleContainerTools/distroless): what is (and isn't) in the base image, and the `:nonroot` tags.
- [Docker Compose](https://docs.docker.com/compose/): running the service with its friends on your laptop.
- [Kubernetes basics](https://kubernetes.io/docs/tutorials/kubernetes-basics/): Pods, Deployments and Services, hands on.
- [kind quick start](https://kind.sigs.k8s.io/docs/user/quick-start/): a real cluster in Docker; `kind` is installed.
- [Configure liveness, readiness and startup probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/): the reference for section 2.
- [ConfigMaps](https://kubernetes.io/docs/concepts/configuration/configmap/) and [Secrets](https://kubernetes.io/docs/concepts/configuration/secret/); [The Twelve-Factor App: Config](https://12factor.net/config).
- [Container-aware GOMAXPROCS](https://go.dev/blog/container-aware-gomaxprocs): what Go 1.25 changed for CPU limits.
- [OpenTelemetry Go: getting started](https://opentelemetry.io/docs/languages/go/getting-started/) and [Traces](https://opentelemetry.io/docs/concepts/signals/traces/).
- [Prometheus: instrumenting a Go application](https://prometheus.io/docs/guides/go-application/).
- [golangci-lint](https://golangci-lint.run/), [Go vulnerability management](https://go.dev/doc/security/vuln/), [Building and testing Go in GitHub Actions](https://docs.github.com/en/actions/use-cases-and-examples/building-and-testing/building-and-testing-go).
- [Perfectly reproducible, verified Go toolchains](https://go.dev/blog/rebuild); [GoReleaser](https://goreleaser.com/) for release archives.
- [Cobra](https://cobra.dev/) ([source](https://github.com/spf13/cobra)) and [ko](https://ko.build/).
- [The Kubebuilder Book](https://book.kubebuilder.io/) and [controller-runtime](https://pkg.go.dev/sigs.k8s.io/controller-runtime).

## 1. Containers: multi-stage builds, distroless, Compose

A container image is how most teams ship a service today, and Go makes unusually small and safe ones.
This section shows how to build one, why each line of the Dockerfile is there, and how to run the
service next to its dependencies on your laptop.

A container is an ordinary Linux process with a restricted view: its own filesystem root, process IDs
and network (namespaces), and capped CPU and memory (cgroups). Liz Rice builds one in Go in 40 minutes.
An *image* is the filesystem plus metadata: the user, the entry point, the exposed ports.

Go suits containers. Build with `CGO_ENABLED=0` and you get one static binary that needs no libc, no
runtime and no shell, so the image can hold the binary and almost nothing else.

**Multi-stage build.** Compile in a big image and copy only the binary into a tiny one:

```dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/hello ./cmd/hello

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hello /hello
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/hello"]
```

- `COPY go.mod go.sum` and `go mod download` come before `COPY . .`. Docker caches each layer, so the
  dependency download is reused until the dependencies change, not on every code edit.
- The final image is `golang:1.27` (1.34 GB) for the build, and 20.6 MB to ship.
- Add a `.dockerignore` (`.git`, docs, local binaries) so the build context stays small.

**Distroless** images hold CA certificates, time zone data and `/etc/passwd`, and nothing else: no shell,
no package manager, no `curl`. Attackers get nothing to work with, and so do you:
`docker exec … /bin/sh` fails with `stat /bin/sh: no such file or directory`. Debug from outside with
logs, metrics and `kubectl debug`.

**Run as a numeric non-root user.** The `:nonroot` tag sets `USER nonroot`, a *name*. Kubernetes's
`runAsNonRoot: true` can't check a name, so the pod never starts:

```
Error: container has runAsNonRoot and image has non-numeric user (nonroot), cannot verify user is non-root
```

`USER 65532:65532` (the same account, by number) fixes it. That is why the Dockerfile above says so.

**Compose** runs the service and its dependencies together on your machine. Here Prometheus scrapes
the service:

```yaml
services:
  hello:
    build: {context: ., args: {VERSION: v0.1.0}}
    environment: {GREETING: mhoro, DRAIN: 2s}
    ports: ["18091:8080"]
  prometheus:
    image: prom/prometheus:v3.13.4
    volumes: ["./prometheus.yml:/etc/prometheus/prometheus.yml:ro"]
    ports: ["19090:9090"]
    depends_on: [hello]
```

`docker compose up -d --build`, then `curl localhost:18091/hello/compose` prints `mhoro, compose`.
Prometheus's `up` query shows the `hello` target at 1. `docker compose down` removes it all. Inside the
compose network, services reach each other by service name (`hello:8080`). That is the address the
scrape target in `prometheus.yml` needs. Inside the Prometheus container, `localhost` is Prometheus
itself, and `18091` is a port on your machine, not on the compose network.

**ko** builds Go images without a Dockerfile or Docker build. It compiles on your machine and layers
the binary onto a distroless base:
`KO_DOCKER_REPO=kind.local KIND_CLUSTER_NAME=dev ko build -B ./cmd/hello` loads the image straight into a
kind cluster. Use a Dockerfile when you need control over the build, and ko when all you need is the Go
binary shipped.

## 2. Kubernetes for Go services

Kubernetes is where most Go services run in production. You need only a handful of its objects, but
you do need to understand the conversation between your process and the cluster: probes, signals and
resource limits. Get those right and a rollout becomes a non-event.

Kubernetes runs your containers on a cluster and keeps them in the state you *declare*. You post
objects to the API server. Controllers compare each object's spec (desired) with the world (actual)
and act until they match. The objects a Go service needs:

| Object | Job |
|--------|-----|
| Pod | one or more containers scheduled together; disposable |
| Deployment | keeps N identical Pods running; rolls out new images gradually |
| Service | a stable name and virtual IP in front of the ready Pods (`http://hello`) |
| ConfigMap / Secret | configuration and credentials, injected as env vars or files |

**A local cluster:** `kind create cluster --name dev`, then `kind load docker-image hello:v0.1.1 --name dev`
(kind's nodes can't see your local images otherwise), then `kubectl apply -f k8s/`. Give images a
version tag, as here. With `:latest` or no tag, Kubernetes defaults to `imagePullPolicy: Always`, tries
a registry, and the pod ends in `ImagePullBackOff` even though the image is loaded. The `--name` must
match the cluster you created, too. The container part of the Deployment:

```yaml
# fragment: spec.template.spec of the Deployment
terminationGracePeriodSeconds: 20
containers:
  - name: hello
    image: hello:v0.1.1
    ports: [{containerPort: 8080, name: http}]
    envFrom: [{configMapRef: {name: hello-config}}]
    resources:
      requests: {cpu: 100m, memory: 32Mi}
      limits: {cpu: 500m, memory: 64Mi}
    livenessProbe:
      httpGet: {path: /healthz, port: http}
    readinessProbe:
      httpGet: {path: /readyz, port: http}
      periodSeconds: 2
    securityContext: {runAsNonRoot: true, readOnlyRootFilesystem: true, allowPrivilegeEscalation: false}
```

**Probes** are how the kubelet asks your process about itself:

- **liveness** ("am I stuck?") failing means *restart me*. Keep it cheap and local. Never check the
  database here, or a database blip restarts every pod at once.
- **readiness** ("should I get traffic?") failing removes the pod from the Service, with no restart.
  Fail it while starting up, while draining, or when a dependency the pod can't work without is gone.
- **startup** protects slow starters: liveness doesn't run until startup has passed once.

**Graceful shutdown.** On a rollout or scale-down, Kubernetes sends `SIGTERM`, waits
`terminationGracePeriodSeconds`, then sends `SIGKILL`. Removing the pod from the Service happens *in
parallel*, so a pod that exits at once drops requests still on their way. The service therefore fails
readiness first, waits, then drains (unit 13's `Shutdown`):

```go
// fragment: the end of run()
select {
case err := <-errc:
	return err
case <-ctx.Done(): // signal.NotifyContext(..., os.Interrupt, syscall.SIGTERM)
}
ready.Store(false) // /readyz now returns 503: endpoints controller removes us
slog.Info("draining", "for", cfg.drain)
time.Sleep(cfg.drain)
shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
return srv.Shutdown(shutCtx) // finish in-flight requests, then return
```

Checked locally: after `kill -TERM`, `/readyz` answered `503` during the drain, then the log said `stopped`.

Keep `terminationGracePeriodSeconds` longer than the drain plus the shutdown timeout (here 20 s against
5 s plus 10 s). If it's shorter, `SIGKILL` can arrive before the drain and the shutdown finish, and
the requests still in flight are cut off.

**Config and secrets.** Twelve-factor config comes from the environment: the ConfigMap's keys become
`GREETING=sawubona` and `DRAIN=5s` through `envFrom`. Mount Secrets as files
(`volumeMounts` → `/etc/secrets/db-password`) and read them with `os.ReadFile`. Files can be rotated
without a restart, and they don't leak into `ps` output or crash dumps the way environment variables
do. A Secret is only base64, not encryption, so limit who can read it with RBAC.

**Resources and the Go runtime.** Since Go 1.25, `GOMAXPROCS` follows the container's CPU *limit*
(not the request), so a pod limited to 500m CPU doesn't run 64 scheduler threads on a 64-core node.
Memory is your job: set `GOMEMLIMIT` a little under the memory limit, so the GC works harder before
the kernel kills the pod (OOMKilled). `valueFrom.resourceFieldRef: {resource: limits.memory}` puts the
limit in bytes into the environment. Unit 18 shows both from inside the process.

## 3. Observability: OpenTelemetry and Prometheus

Once a service runs somewhere you can't attach a debugger, what it reports about itself is all you
have. This section adds the two signals you haven't met yet, metrics and traces, and the rules that keep
them cheap and useful.

Three signals answer three questions:

- **logs** (`log/slog`, unit 13): what happened to *this* request.
- **metrics**: how much and how fast, across all requests, cheap to keep for months.
- **traces**: where the time went in one request as it crosses services.

**Prometheus metrics.** Prometheus *pulls*: it scrapes `GET /metrics` every few seconds. The client
library gives counters (only go up), gauges (go up and down) and histograms (distributions, for
latency):

```go
// fragment
var requests = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "hello_requests_total",
	Help: "Requests handled, by path and status code.",
}, []string{"path", "code"})

var latency = promauto.NewHistogram(prometheus.HistogramOpts{
	Name:    "hello_request_duration_seconds",
	Help:    "Request latency.",
	Buckets: prometheus.DefBuckets,
})

// in main: mux.Handle("GET /metrics", promhttp.Handler())
// in the handler: requests.WithLabelValues("/hello", "200").Inc(); latency.Observe(secs)
```

After one request, `curl /metrics` showed (cut):

```
hello_request_duration_seconds_bucket{le="0.005"} 1
hello_request_duration_seconds_sum 0.000205364
hello_request_duration_seconds_count 1
hello_requests_total{code="200",path="/hello"} 1
```

- Name metrics `<app>_<what>_<unit>`, and add `_total` to counters.
- Every distinct label combination is a separate time series. Never put user IDs, URLs with IDs or
  error strings in labels: that is a *cardinality* explosion.
- Measure **RED** for every service: Rate, Errors, Duration. The default registry already exports
  `go_goroutines`, `go_memstats_*` and process metrics.

**OpenTelemetry traces.** A trace is a tree of *spans*. Each span has a name, a start and end time, and
attributes, and they share one trace ID. Set up a `TracerProvider` once, with an exporter: stdout while
developing, OTLP to a collector (then Tempo or Jaeger) in production.

```go
// fragment: setup in run(), then one span in a handler
exp, err := stdouttrace.New()
if err != nil {
	return err
}
tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
otel.SetTracerProvider(tp)
defer tp.Shutdown(context.Background()) // flush buffered spans on exit

_, span := tracer.Start(r.Context(), "hello")
defer span.End()
span.SetAttributes(attribute.String("hello.name", name))
```

The batcher holds spans in memory and exports them in groups, so a program that exits without
`tp.Shutdown` loses the last ones. That's why the `defer` is there, and why a short demo that skips it
can print no spans at all.

**Propagation** is what joins services into one trace: the client injects a W3C `traceparent` header,
and the server extracts it. `otelhttp` does both:

```go
// fragment
otel.SetTextMapPropagator(propagation.TraceContext{})
srv := httptest.NewServer(otelhttp.NewHandler(mux, "server"))       // server side
client := http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)} // client side
```

In the check program, the server saw `traceparent`, and the three spans (`caller`, the client's `GET`,
and the server's `GET /hi`, named from the ServeMux pattern) all had the same trace ID. Always pass
`r.Context()` (or the ctx you were given) down the call chain, because the span travels in the context.

**Profiling in production.** Mount `net/http/pprof` on a separate admin port, never the public one.
Go 1.27 adds `/debug/pprof/goroutineleak`: goroutines blocked on something nothing can ever unblock.
Go 1.25's `runtime/trace.FlightRecorder` keeps the last few seconds of execution trace in memory, so
you can save it when something goes wrong.

## 4. CI/CD, releases and CLIs with Cobra

So far every check ran on your machine. CI runs the same checks on every push, a release turns a
version into something you can name and rebuild, and a small CLI is often the first tool a team builds
around its services. This section covers all three.

**CI** runs on every push the same checks the marker runs here, plus a linter and a vulnerability scan.
In GitHub Actions:

```yaml
# fragment: .github/workflows/ci.yml, the test job
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: {go-version-file: go.mod}
      - run: go vet ./...
      - run: go test -race -cover ./...
      - uses: golangci/golangci-lint-action@v9
        with: {version: v2.14.0}
      - run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

A second job that runs on `v*` tags builds the image and pushes it to a registry
(`docker/login-action`, `docker/build-push-action`, with `VERSION=${{ github.ref_name }}`).

**golangci-lint** runs dozens of linters at once. Pin its version, and keep a `.golangci.yml`
(format `version: "2"`). It is stricter than `go vet`. On the example service it reported:

```
cmd/hello/main.go:79:19: Error return value of `tp.Shutdown` is not checked (errcheck)
cmd/hello/main.go:83:61: unused-parameter: parameter 'r' seems to be unused, consider removing or renaming it as _ (revive)
```

**govulncheck** reports known vulnerabilities that your code *actually calls*, by tracing call
paths, not just the ones listed in go.mod. It covers the standard library too. On this machine it
flagged issues in Go 1.27.1's `net/http` that a later 1.27 patch release fixes. The fix for those is a
newer toolchain, not a code change.

**Releases.** Tag with semantic versions (`v1.4.0`). Stamp the version into the binary, and keep builds
reproducible:

```
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=v1.2.3" -o hello ./cmd/hello
```

- `-X main.version=…` sets a package-level `var version = "dev"` at link time.
- `-s -w` drops the symbol tables (15.2 MB → 10.2 MB here). `-trimpath` removes your local paths.
- `go version -m hello` prints the Go version and every dependency with its checksum.
  `debug.ReadBuildInfo()` reads the same data, including `vcs.revision`, from inside the program.
- GoReleaser turns a tag into archives for every OS/arch, checksums and images. Plain `go build` in a
  loop works too.

**CLIs with Cobra.** The standard `flag` package is fine for one command. Cobra adds subcommands
(`hctl check`), POSIX flags (`-t 500ms`, `--timeout`), help, shell completion and argument validation.
Kubernetes's `kubectl`, `hugo` and `gh` use it.

```go
// fragment
root := &cobra.Command{Use: "hctl", Short: "Health tools for our services", SilenceUsage: true}
var timeout time.Duration
check := &cobra.Command{
	Use:   "check URL...",
	Short: "GET /readyz on each service",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := &http.Client{Timeout: timeout}
		return checkAll(cmd.OutOrStdout(), client, args) // returns an error if any is down
	},
}
check.Flags().DurationVarP(&timeout, "timeout", "t", 2*time.Second, "per-request timeout")
root.AddCommand(check)
// main: if err := root.Execute(); err != nil { os.Exit(1) }
```

```
$ hctl check -t 500ms http://127.0.0.1:18082 http://127.0.0.1:18099
http://127.0.0.1:18082       200 OK
http://127.0.0.1:18099       down
Error: 1 of 2 not ready
$ echo $?
1
```

- Use `RunE` and return errors. Cobra prints `Error: …`, and `main` turns it into the exit status.
- `SilenceUsage: true` stops Cobra printing the whole usage text after a run-time error. Keep usage
  for wrong arguments only.
- Write to `cmd.OutOrStdout()`, not `os.Stdout`. A test then does `cmd.SetOut(&buf)`,
  `cmd.SetArgs([]string{"check", url})` and `cmd.Execute()`.

## 5. Extending Kubernetes: writing an operator

Most of what you write for Kubernetes is configuration, but sometimes the cluster needs to do something
it has no built-in support for. A controller is how you teach it, and writing one shows you how
Kubernetes itself works underneath.

Every built-in Kubernetes feature is a **controller**. It watches some objects and reconciles: reads
the desired state, looks at the actual state, and makes one step towards the desired state. An
*operator* is a controller you write, often for a Custom Resource (CRD) such as `kind: Database`.

Three rules make reconcilers correct:

1. **Level-triggered, not edge-triggered.** `Reconcile` gets a name, not an event. Recompute everything
   from current state every time. Events are only hints, and some get dropped or merged.
2. **Idempotent.** Running it twice does nothing the second time.
3. **Return errors to retry.** controller-runtime requeues with backoff. Use
   `ctrl.Result{RequeueAfter: d}` to poll something outside the cluster.

A real example: restart a Deployment when its ConfigMap changes. It hashes the ConfigMap's data into a
pod-template annotation, and the change in the template makes the Deployment roll:

```go
// fragment
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var cm corev1.ConfigMap
	if err := r.Get(ctx, req.NamespacedName, &cm); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err) // deleted: nothing to do
	}
	target, ok := cm.Labels["reload.example.com/deployment"]
	if !ok {
		return ctrl.Result{}, nil
	}
	var dep appsv1.Deployment
	if err := r.Get(ctx, types.NamespacedName{Namespace: cm.Namespace, Name: target}, &dep); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	want := hashData(cm.Data) // sha256 of the sorted key=value lines
	if dep.Spec.Template.Annotations[hashAnno] == want {
		return ctrl.Result{}, nil // already done: idempotent
	}
	patch := client.MergeFrom(dep.DeepCopy())
	if dep.Spec.Template.Annotations == nil {
		dep.Spec.Template.Annotations = map[string]string{}
	}
	dep.Spec.Template.Annotations[hashAnno] = want
	return ctrl.Result{}, r.Patch(ctx, &dep, patch)
}
```

It is registered with `ctrl.NewControllerManagedBy(mgr).For(&corev1.ConfigMap{}).Complete(r)` and started
with `mgr.Start(ctrl.SetupSignalHandler())`. Run from a laptop against kind, `kubectl patch configmap …`
changed the annotation to a new hash, the Deployment rolled, and the new pods answered with the new
greeting.

**Tooling.**

- **Kubebuilder** scaffolds an operator project: `kubebuilder init`, then
  `kubebuilder create api --group apps --version v1 --kind Greeter`. It isn't installed here; get it from
  its releases page.
- You edit the Go types (`GreeterSpec`, `GreeterStatus`) and add *markers* such as
  `// +kubebuilder:validation:Minimum=1` and `// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;patch`.
- **controller-gen** (installed) turns the markers into CRD YAML, RBAC rules and `DeepCopy` methods.

**Testing.** For unit tests, `sigs.k8s.io/controller-runtime/pkg/client/fake` gives an in-memory client:
build it with the objects, call `Reconcile`, then `Get` and assert. For integration tests, **envtest**
(`setup-envtest` is installed) starts a real API server and etcd without nodes.

Update **status**, not spec, to report what you observed (`r.Status().Update`). Add an *owner
reference* to what you create, so it is garbage-collected along with its owner.

## Key points

- Multi-stage build plus `CGO_ENABLED=0` plus distroless gives a ~20 MB image with no shell. Use a
  *numeric* `USER` so `runAsNonRoot` can verify it.
- Copy `go.mod`/`go.sum` and download modules before copying the source, so layer caching works.
- Liveness means "restart me": keep it cheap and dependency-free. Readiness means "send me traffic":
  fail it while starting and draining.
- On `SIGTERM`: fail readiness, wait, `Shutdown`, then exit before the grace period ends.
- `GOMAXPROCS` follows the CPU limit (Go 1.25+); set `GOMEMLIMIT` under the memory limit yourself.
- Metrics: RED for every service, low-cardinality labels. Traces: one `TracerProvider`, a propagator,
  and `ctx` passed everywhere.
- CI runs `vet`, `test -race`, golangci-lint (pinned) and govulncheck. Releases stamp the version with
  `-ldflags -X` and build with `-trimpath`.
- Cobra: `RunE`, `SilenceUsage`, `cmd.OutOrStdout()` so commands are testable.
- Reconcilers are level-triggered, idempotent and retry by returning errors. Test them with the fake
  client, then envtest.

## If you get stuck

| What you see | What it usually means | Where to look |
|--------------|-----------------------|---------------|
| `ErrImagePull`, then `ImagePullBackOff` | The node can't find the image: it wasn't loaded with `kind load docker-image`, the `--name` names another cluster, or the tag is `:latest`, so Kubernetes tries a registry. | Section 2, A local cluster |
| `CreateContainerConfigError` and "image has non-numeric user" | The image's `USER` is a name and the pod sets `runAsNonRoot`. Use `USER 65532:65532`. | Section 1, Run as a numeric non-root user |
| `CrashLoopBackOff` | The process exits soon after it starts, often on bad config or a Secret file that isn't mounted where the code reads it. `kubectl logs <pod> --previous` shows the last run's output. | Section 2, Config and secrets |
| `Running`, but `READY` stays `0/1` | Readiness fails: a wrong path or port in the probe, or the ready flag is never set. `kubectl describe pod` lists the probe failures under Events. | Section 2, Probes |
| `RESTARTS` keeps climbing while the logs look fine | Liveness fails, so the kubelet restarts a healthy process: a wrong path, or a check on a dependency. | Section 2, Probes |
| A few requests fail during `kubectl rollout restart` | The pod stops before the Service stops sending it traffic, or the grace period ends before the drain does. | Section 2, Graceful shutdown |
| Prometheus shows the target down, or a query returns nothing | `prometheus.yml` scrapes `localhost` or the host port. Inside compose, use the service name and the container's port. | Section 1, Compose |
| No spans printed, or each service's spans have their own trace ID | `tp.Shutdown` never ran, so buffered spans were lost; or the propagator isn't set, or a handler started from `context.Background()` instead of `r.Context()`. | Section 3, OpenTelemetry traces and Propagation |

Still stuck? Reread the section the table points to, then the matching reading (the Kubernetes page on
probes covers most pod puzzles). In the VS Code panel, `/hint` followed by the task name gives you one
hint at a time, never the answer.

## Check yourself

1. Why does the Dockerfile copy `go.mod` and `go.sum` and run `go mod download` before `COPY . .`?
2. A pod is stuck in `CreateContainerConfigError` with "image has non-numeric user". What two fixes are there?
3. Your liveness probe pings Postgres. What happens to the whole Deployment during a 30-second database failover?
4. Why does the service sleep after failing readiness instead of calling `Shutdown` at once?
5. Which of these is a safe Prometheus label: `method`, `user_id`, `status_code`, `request_path` (with IDs in it)?
6. A reconciler crashes halfway through. Why is that safe if it is level-triggered and idempotent?

<details><summary>Answers</summary>

1. Layer caching. The module download layer is reused until `go.mod`/`go.sum` change, so ordinary code edits rebuild quickly. (Section 1, Multi-stage build.)
2. Use `USER 65532:65532` (numeric) in the image, or set `runAsUser: 65532` in the pod's `securityContext`. (Section 1, Run as a numeric non-root user.)
3. Every pod fails liveness and is restarted, possibly all at once, which turns a short blip into an outage. Dependencies belong in readiness, if anywhere. (Section 2, Probes.)
4. Removing the pod from the Service's endpoints happens in parallel with `SIGTERM`. During the sleep, traffic stops arriving; then `Shutdown` finishes the requests in flight. (Section 2, Graceful shutdown.)
5. `method` and `status_code`. Both have few values. User IDs and raw paths have unbounded values: a cardinality explosion. (Section 3, Prometheus metrics.)
6. The next reconcile recomputes from current state and finishes the job. Steps that were already done are no-ops. (Section 5, the three rules.)

</details>
