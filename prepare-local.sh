#! /bin/bash

echo "preparing mother service image and kubernetes configs..."

docker build -f ./deploy/Dockerfile-IR-Local -t challenge-mother-service:latest .

kind load docker-image challenge-mother-service:latest --name desktop

kubectl apply -f ./deploy/secret-local.yml

echo "ALL SET!"