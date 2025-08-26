
REGISTRY=ghcr.io/kare/devops-with-kubernetes

todoapp:
	go build .

.PHONY: docker-build
docker-build:
	docker build -t $(REGISTRY)/todoapp:latest .

.PHONY: docker-push
docker-push:
	docker push $(REGISTRY)/todoapp:latest

.PHONY: kube-deploy
kube-deploy:
	kubectl create deployment todoapp-dep --image=$(REGISTRY)/todoapp:latest

.PHONY: clean
clean:
	$(RM) log_output

