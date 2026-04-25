// Ingest example — same semantics as YAML/JSON/TOML equivalents
id           = "host-debug-equiv"
label        = "Host debug (equiv)"
description  = "Minimal host debug layout for format equivalence tests"
tags         = ["debug", "host"]
target_types = ["host"]

window "main" {
  focus = true
  pane {
    tool        = "ssh"
    target_ref  = "primary"
  }
  pane {
    tool  = "btop"
    split = "right"
  }
}
