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


if [[ "$(echo "$DOCKERFILE" | tr '[:upper:]' '[:lower:]')" == *vendor ]]; then
  echo "vendoring"
  rm -rfv ./vendor > /dev/null
  go mod vendor

  # === Auto-detect host architecture and set GOARCH for Linux container ===
  HOST_ARCH=$(uname -m)
  case "$HOST_ARCH" in
      arm64|aarch64)
          GOARCH="arm64"
          ;;
      x86_64|amd64)
          GOARCH="amd64"
          ;;
      *)
          echo "Warning: Unknown architecture '$HOST_ARCH'. Defaulting to amd64."
          GOARCH="amd64"
          ;;
  esac

  echo "Detected host architecture: $HOST_ARCH → Building for linux/$GOARCH"

  CGO_ENABLED=0 GOOS=linux GOARCH=$GOARCH go build -ldflags="-w -s" -tags static,musl -o main ./

  rm -rfv ./vendor > /dev/null
fi

echo "preparing mother service image and kubernetes configs..."
echo "Using Dockerfile: $DOCKERFILE"

docker build -f ./deploy/$DOCKERFILE -t challenge-mother-service:latest .

kind load docker-image challenge-mother-service:latest --name desktop

kubectl apply -f ./deploy/secret-local.yml

echo "ALL SET!"