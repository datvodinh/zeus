# The OpenBao Agent beside the broker (production stack). It signs in with the broker's AppRole, keeps the token
# in a file the broker reads on every call, and writes the broker's secrets out as an env file (BROKER_ENV_FILE).
# Both land on a memory-only volume that only the broker's user reads.

vault {
  address = "http://openbao:8200"
}

auto_auth {
  method {
    type = "approle"
    config = {
      role_id_file_path                   = "/openbao/approle/role-id"
      secret_id_file_path                 = "/openbao/approle/secret-id"
      remove_secret_id_file_after_reading = false
    }
  }
  sink {
    type = "file"
    config = {
      path = "/run/broker/token"
      mode = 0600
    }
  }
}

template_config {
  exit_on_retry_failure = true
  # The broker patches its own secret when the owner makes its GitHub App: the env file follows within a minute, so
  # a restart soon after still has it.
  static_secret_render_interval = "1m"
}

template {
  source               = "/openbao/config/broker.env.ctmpl"
  destination          = "/run/broker/broker.env"
  perms                = "0600"
  error_on_missing_key = true
}
