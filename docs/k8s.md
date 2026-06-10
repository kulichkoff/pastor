# Kubernetes Configuration Explained

This project uses `minikube` for local k8s set up and testing purposes. It runs a single-node Kubernetes cluster inside a Docker container on dev machine.

```bash
# install minikube (macOS example, see minikube.sigs.k8s.io for others)
brew install minikube kubectl

# start a cluster
minikube start --driver=docker --cpus=4 --memory=4g

# enable the ingress controller addon to attach NGINX properly
minikube addons enable ingress

# point a shell at minikube's Docker daemon
# so image builds land inside the cluster, not dev host
eval $(minikube -p minikube docker-env)

# build the images so they're available to the cluster
docker build -f deployments/Dockerfile --build-arg SERVICE=api -t pastor-api:local .
docker build -f deployments/Dockerfile --build-arg SERVICE=hash_service -t pastor-hash:local .

# apply the manifests
kubectl apply -f deployments/k8s

# get the cluster IP to hit in dev browser
minikube ip
```

## Configuration Explanation

All the configuration is placed in `deployments/k8s/` directory following known naming principles.

- `namespace.yaml` describes the namespace of **Pastor** cluster
- `api-deployment.yaml` is a deployment of the API Go microservice (`cmd/api/`)
- `api-service.yaml` — "service", stable DNS name, load balances across all API microservice pods
- `hash-deployment.yaml` and `hash-service.yaml` with the same pattern as above
- `ingress.yaml`replaces the hand-written `deployments/nginx.conf`, the Ingress Controller handles the NGINX config generation

## Secrets

I prefer to manage secrets in Docker compose way using `*_FILE` environment variables and passing secrets as mounted files.

Just to create new secrets within the `pastor` namespace:

```bash
kubectl create secret generic pastor-secrets \
  -n pastor \
  --from-literal=db-user=pastor \
  --from-literal=db-password=changeme \
  --from-literal=minio-root-user=minioadmin \
  --from-literal=minio-root-password=changeme \
  --from-literal=s3-access-key=minioadmin \
  --from-literal=s3-secret-key=changeme

# Verify
kubectl get secrets -n pastor
kubectl describe secret pastor-secrets -n pastor # only keys
```

## Cleanup

Remove just the Pastor resources

```bash
kubectl delete namespace pastor
# it removes every resource inside the namespace
# (Deployments, Services, Ingress, Pods) in one command
```
