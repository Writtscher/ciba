resource "keycloak_realm" "ciba" {
  realm   = var.realm_name
  enabled = true

  internationalization {
    supported_locales = ["de", "en"]
    default_locale    = "de"
  }
}

# Listeners get every user event; events_enabled only controls storing them in the database.
resource "keycloak_realm_events" "ciba" {
  realm_id         = keycloak_realm.ciba.id
  events_listeners = ["jboss-logging", "ciba-nats"]
}

resource "keycloak_group" "agent" {
  realm_id = keycloak_realm.ciba.id
  name     = var.agent_group_name
}

resource "keycloak_user" "user" {
  for_each = { for user in var.users : user.username => user }

  realm_id       = keycloak_realm.ciba.id
  username       = each.value.username
  enabled        = true
  first_name     = each.value.first_name
  last_name      = each.value.last_name
  email          = each.value.email
  email_verified = true

  initial_password {
    value     = each.value.password
    temporary = false
  }
}

resource "keycloak_user_groups" "agent" {
  for_each = { for user in var.users : user.username => user if user.agent }

  realm_id  = keycloak_realm.ciba.id
  user_id   = keycloak_user.user[each.key].id
  group_ids = [keycloak_group.agent.id]
}

resource "keycloak_openid_client" "ciba" {
  realm_id                        = keycloak_realm.ciba.id
  client_id                       = "ciba"
  name                            = "ciba"
  enabled                         = true
  access_type                     = "CONFIDENTIAL"
  client_authenticator_type       = "client-secret"
  client_secret                   = var.client_secret
  standard_flow_enabled           = true
  direct_access_grants_enabled    = false
  valid_redirect_uris             = var.redirect_uris
  valid_post_logout_redirect_uris = ["+"]
  web_origins                     = ["+"]
}

resource "keycloak_generic_protocol_mapper" "ciba_actor" {
  realm_id        = keycloak_realm.ciba.id
  client_id       = keycloak_openid_client.ciba.id
  name            = "ciba-actor"
  protocol        = "openid-connect"
  protocol_mapper = "ciba-actor-mapper"

  config = {
    "access.token.claim"        = "true"
    "id.token.claim"            = "true"
    "userinfo.token.claim"      = "true"
    "introspection.token.claim" = "true"
  }
}

resource "keycloak_authentication_flow" "ciba_browser" {
  realm_id    = keycloak_realm.ciba.id
  alias       = "ciba-browser"
  description = "Browser flow with the CIBA authenticator for members of the ${var.agent_group_name} group"
}

resource "keycloak_authentication_execution" "cookie" {
  realm_id          = keycloak_realm.ciba.id
  parent_flow_alias = keycloak_authentication_flow.ciba_browser.alias
  authenticator     = "auth-cookie"
  requirement       = "ALTERNATIVE"
  priority          = 10
}

resource "keycloak_authentication_subflow" "forms" {
  realm_id          = keycloak_realm.ciba.id
  parent_flow_alias = keycloak_authentication_flow.ciba_browser.alias
  alias             = "ciba-browser-forms"
  description       = "Username/password, then the CIBA page for agents"
  requirement       = "ALTERNATIVE"
  priority          = 20
}

resource "keycloak_authentication_execution" "username_password" {
  realm_id          = keycloak_realm.ciba.id
  parent_flow_alias = keycloak_authentication_subflow.forms.alias
  authenticator     = "auth-username-password-form"
  requirement       = "REQUIRED"
  priority          = 10
}

resource "keycloak_authentication_execution" "ciba" {
  realm_id          = keycloak_realm.ciba.id
  parent_flow_alias = keycloak_authentication_subflow.forms.alias
  authenticator     = "ciba-authenticator"
  requirement       = "REQUIRED"
  priority          = 20
}

resource "keycloak_authentication_execution_config" "ciba" {
  realm_id     = keycloak_realm.ciba.id
  execution_id = keycloak_authentication_execution.ciba.id
  alias        = "ciba-agent-group"

  config = merge(
    { "ciba.group" = "/${var.agent_group_name}" },
    var.request_lifespan_seconds == null ? {} : { "ciba.lifespan" = tostring(var.request_lifespan_seconds) },
  )
}

resource "keycloak_authentication_bindings" "ciba" {
  realm_id     = keycloak_realm.ciba.id
  browser_flow = keycloak_authentication_flow.ciba_browser.alias

  depends_on = [
    keycloak_authentication_execution.cookie,
    keycloak_authentication_execution.username_password,
    keycloak_authentication_execution_config.ciba,
  ]
}
