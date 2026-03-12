IMAGE ?= 192.168.1.200:5000/archlabs/czech-crown-sync
TAG ?= v1.10
PLATFORM_AMD ?= linux/amd64
PLATFORM_ARM ?= linux/arm64
KUBECTL ?= kubectl
KUBECTL_APPLY_FLAGS ?= --validate=false
K8S_APPLY_FILES := k8s/namespace.yaml k8s/configmap.yaml k8s/secrets.yaml k8s/deployment.yaml k8s/service.yaml k8s/ingress.yaml k8s/cronjob.yaml

build:
	docker build -t czech-crown-sync .

run: build
	docker run -p 8080:8080 -e "DB_HOST=dev-postgresql.infra.svc.cluster.local" -e "DB_USER=postgres" -e "DB_PASSWORD=qwerty12345" -e "DB_NAME=czech_crown" czech-crown-sync

push:
	docker tag czech-crown-sync $(IMAGE):$(TAG)
	docker push $(IMAGE):$(TAG)

push-amd:
	docker buildx build --platform $(PLATFORM_AMD) -t $(IMAGE):$(TAG)-amd64 --push .

push-arm:
	docker buildx build --platform $(PLATFORM_ARM) -t $(IMAGE):$(TAG)-arm64 --push .

k8s-deploy:
	@for file in $(K8S_APPLY_FILES); do \
		$(KUBECTL) apply $(KUBECTL_APPLY_FLAGS) -f $$file; \
	done

k8s-delete:
	$(KUBECTL) delete -f k8s/namespace.yaml

.PHONY: build run push push-multiarch k8s-deploy k8s-delete
