output "realm_id" {
  description = "ID of the realm."
  value       = keycloak_realm.ciba.id
}

output "client_id" {
  description = "Internal ID of the client ciba."
  value       = keycloak_openid_client.ciba.id
}
