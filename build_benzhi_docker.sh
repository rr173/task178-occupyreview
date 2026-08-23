#!/bin/bash
set -e

IMAGE_NAME=${1:-my-project}
DOCKER_PLATFORM=${2:-linux/amd64}

docker build --platform "$DOCKER_PLATFORM" -f benzhi.Dockerfile -t "$IMAGE_NAME" .

echo ""
echo "✅ Docker image '$IMAGE_NAME' built successfully!"
echo ""
echo "📋 Next steps (for testing):"
echo "  • Run smoke test：docker run --rm $IMAGE_NAME:latest"
echo "  • Interactive shell：docker run -it --entrypoint /bin/sh $IMAGE_NAME:latest"
echo ""
