# The OpenBao server of the compose stacks: one node, its data on disk, unsealed by a key file.
#
# The seal key opens everything OpenBao holds, so it must not sit with the data: the stacks mount it from its own
# folder (deploy/prod: BAO_SEAL_DIR), which belongs on other storage and in another backup than /openbao/data.
# Where a cloud KMS is at hand, replace this stanza with its seal (docs/product/infrastructure/run-a-broker.md, OpenBao).

ui            = false
disable_mlock = true
api_addr      = "http://openbao:8200"
cluster_addr  = "http://openbao:8201"

# Compose-internal only: the stacks publish this port on loopback at most.
listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = true
}

storage "raft" {
  path    = "/openbao/data"
  node_id = "openbao"
}

# Every call, the broker's sealing and opening of credentials among them, with who made it. Values are hashed
# in it, never written out. OpenBao answers no call it cannot write here, so watch this folder's space and rotate
# the file (move it away, then send the server SIGHUP).
audit "file" "file" {
  options {
    file_path = "/openbao/audit/audit.log"
  }
}

seal "static" {
  current_key_id = "1"
  current_key    = "file:///openbao/seal/unseal.key"
}
