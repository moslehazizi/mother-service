#! /bin/bash

# Default value
DOCKERFILE="Dockerfile"

# Parse command line arguments
while [[ $# -gt 0 ]]; do
  case $1 in
    --dockerfile)
      if [[ -n "$2" && "$2" != --* ]]; then
        DOCKERFILE="$2"
        shift 2
      else
        echo "Error: --dockerfile flag requires a value (e.g. --dockerfile ./path/to/Dockerfile)"
        exit 1
      fi
      ;;
    *)
      echo "Unknown option: $1"
      echo "Usage: $0 [--dockerfile <path-to-dockerfile>]"
      exit 1
      ;;
  esac
done

echo "preparing mother service image and kubernetes configs..."
echo "Using Dockerfile: $DOCKERFILE"

docker build -f ./deploy/$DOCKERFILE -t challenge-mother-service:latest .

kind load docker-image challenge-mother-service:latest --name desktop

kubectl apply -f ./deploy/secret-local.yml

echo "ALL SET!"