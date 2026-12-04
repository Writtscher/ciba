include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../modules/ciba-realm"
}

inputs = {
  client_secret = "ciba-local-secret"
  redirect_uris = ["http://localhost:*"]

  users = [
    {
      username   = "max.mustermann"
      first_name = "Max"
      last_name  = "Mustermann"
      email      = "max.mustermann@example.com"
      password   = "123456"
    },
  ]
}
