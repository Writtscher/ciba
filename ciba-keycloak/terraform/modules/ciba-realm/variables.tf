variable "realm_name" {
  description = "Name of the realm."
  type        = string
  default     = "ciba"
}

variable "client_secret" {
  description = "Secret of the client ciba-dashboard."
  type        = string
  sensitive   = true
}

variable "redirect_uris" {
  description = "Valid redirect URIs of the client ciba-dashboard."
  type        = list(string)
}

variable "users" {
  description = "Users to create, e.g. test users of a local environment."
  type = list(object({
    username   = string
    first_name = string
    last_name  = string
    email      = string
    password   = string
  }))
  default = []
}
