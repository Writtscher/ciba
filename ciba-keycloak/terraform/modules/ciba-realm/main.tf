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

resource "keycloak_openid_client" "ciba_dashboard" {
  realm_id                        = keycloak_realm.ciba.id
  client_id                       = "ciba-dashboard"
  name                            = "ciba-dashboard"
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
