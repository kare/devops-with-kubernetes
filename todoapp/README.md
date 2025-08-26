kubectl create secret docker-registry ghcr-secret --docker-server=ghcr.io --docker-username=kare --docker-password=XXX
kubectl delete deployment todoapp-dep
kubectl create deployment todoapp-dep --image=ghcr.io/kare/devops-with-kubernetes/todoapp
kubectl get deployments
kubectl get pods
kubectl logs todoapp-dep-7d8d76c494-sc5sz
