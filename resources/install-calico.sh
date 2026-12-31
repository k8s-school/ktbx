#!/bin/bash

# Install Cilium cli and CNI plugin

# @author Fabrice Jammes

set -euo pipefail

# Configuration
CALICO_VERSION="v3.28.2"

kubectl create -f https://raw.githubusercontent.com/projectcalico/calico/$CALICO_VERSION/manifests/tigera-operator.yaml

echo "Wait for the operator CRDs to be served"
kubectl wait --for=condition=Established --timeout=60s \
  crd/installations.operator.tigera.io crd/apiservers.operator.tigera.io

kubectl create -f https://raw.githubusercontent.com/projectcalico/calico/$CALICO_VERSION/manifests/custom-resources.yaml

# The operator creates the calico pods, then reports their state in this resource
echo "Wait for calico to be available"
kubectl wait --for=create tigerastatus/calico --timeout=300s
kubectl wait --for=condition=Available tigerastatus/calico --timeout=600s
