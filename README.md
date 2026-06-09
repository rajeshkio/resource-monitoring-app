# resource-monitoring-app

A small Go HTTP server built for demonstrating Kubernetes pod security hardening and resource management. Used in the article [Hardening Kubernetes pods the right way](https://medium.com/@rk90229).

## Endpoints

| Endpoint | Description |
|---|---|
| `GET /health` | Health check |
| `GET /cache?size=64` | Allocates n KB into memory. Default 64 KB, max 10240 KB |
| `GET /work?duration=500` | Runs CPU-bound work for n milliseconds. Default 500ms, max 10000ms |
| `GET /stats` | Current heap usage, goroutines, cache keys, GC runs |
| `GET /cache/reset` | Clears the in-memory cache and triggers GC |
| `GET /syscall-test` | Tests whether seccomp is blocking the keyctl syscall |

## Files

- `main.go` — application source
- `Dockerfile` — builds a minimal Alpine image, runs as uid 10001
- `deploy.yaml` — hardened Kubernetes deployment with security context, resource limits, readiness probe
- `deploy-insecure.yaml` — baseline deployment with no security settings, used as the starting point in the article

## Usage

```bash
# Deploy insecure baseline
kubectl apply -f deploy-insecure.yaml

# Deploy hardened version
kubectl apply -f deploy.yaml

# Get pod IP
kubectl get pod -l app=resource-monitoring-app -o jsonpath='{.items[0].status.podIP}'

# Run load test
for i in {1..1000}; do
  curl -s "http://<pod-ip>:8080/cache?size=128" > /dev/null
  sleep 0.5
done
```

## Requirements

- Kubernetes cluster with containerd runtime
- kubectl configured against your cluster
- kube-score for manifest validation: `brew install kube-score`
