terraform_binary = "tofu"

locals {
  state_dir = get_env("CIBA_STATE_DIR", "${get_parent_terragrunt_dir()}/.state")
}

generate "backend" {
  path      = "backend.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    terraform {
      backend "local" {
        path = "${local.state_dir}/${path_relative_to_include()}/terraform.tfstate"
      }
    }
  EOF
}

generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    provider "keycloak" {
      url       = "${get_env("KEYCLOAK_URL", "http://localhost:8080")}"
      realm     = "master"
      client_id = "admin-cli"
      username  = "${get_env("KEYCLOAK_USER", "admin")}"
      password  = "${get_env("KEYCLOAK_PASSWORD", "admin")}"
    }
  EOF
}
