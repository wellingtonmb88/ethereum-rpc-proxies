

.PHONY: test docker-up docker-down build kind-create kind-load-app-build k8s-deploy k8s-port-forward

test:
	go test ./...

docker-up:
	docker compose up  --build

docker-down:
	docker compose down

build:
	docker build -t ethereum-proxy-app:latest .

kind-create:
	kind create cluster --name ethereum-proxy-cluster-challenge

kind-load-app-build:
	kind load docker-image ethereum-proxy-app:latest --name ethereum-proxy-cluster-challenge

k8s-install-prometheus-stack:
	helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
	helm install prometheus prometheus-community/kube-prometheus-stack \
  --set grafana.service.type=NodePort \
  --set prometheus.service.type=ClusterIP

k8s-port-forward-prometheus:
	kubectl port-forward svc/prometheus-kube-prometheus-prometheus 9090:9090

k8s-port-forward-grafana:
	kubectl port-forward svc/prometheus-grafana 9080:80 

k8s-deploy:
	kubectl apply -f ./infra/k8s/secret.yaml
	kubectl apply -f ./infra/k8s/metrics-server.yaml
	kubectl apply -f ./infra/k8s/redis-deployment.yaml
	kubectl apply -f ./infra/k8s/deployment.yaml
	kubectl apply -f ./infra/k8s/hpa.yaml
	kubectl apply -f ./infra/k8s/service-monitor.yaml

k8s-restart-deployments:
	kubectl rollout restart deployments 

k8s-port-forward:
	kubectl port-forward svc/ethereum-proxy-app-service 8080:8080

k8s-delete-all:
	kubectl delete services --all
	kubectl delete deployments --all
