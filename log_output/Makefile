
REGISTRY=ghcr.io/kare/devops-with-kubernetes

log_output:
	go build .

.PHONY: docker-build
docker-build:
	docker build -t $(REGISTRY)/log_output:latest .

.PHONY: docker-push
docker-push:
	docker push $(REGISTRY)/log_output:latest

.PHONY: clean
clean:
	$(RM) log_output

