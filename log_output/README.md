kubectl create secret docker-registry ghcr-secret --docker-server=ghcr.io --docker-username=kare --docker-password=XXX
kubectl delete deployment hashgenerator-dep
kubectl create deployment hashgenerator-dep --image=ghcr.io/kare/devops-with-kubernetes/log_output
kubectl get deployments
kubectl get pods
kubectl logs hashgenerator-dep-7d8d76c494-sc5sz
