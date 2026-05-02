#!/bin/sh
set -eu

NODE="valkey-node-1:6379"

KNOWN=$(valkey-cli -h valkey-node-1 -p 6379 cluster info | awk -F: '/cluster_known_nodes/{gsub(/\r/,"",$2); print $2}')

if [ "${KNOWN:-0}" -gt 1 ]; then
    echo "cluster already formed (known_nodes=${KNOWN}), skipping"
    exit 0
fi

echo "creating cluster..."
valkey-cli --cluster create \
    valkey-node-1:6379 \
    valkey-node-2:6379 \
    valkey-node-3:6379 \
    --cluster-replicas 0 \
    --cluster-yes