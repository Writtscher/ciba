variable "realm_name" {
  description = "Name of the realm."
  type        = string
  default     = "ciba"
}

variable "agent_group_name" {
  description = "Name of the top-level group whose members (agents) get the CIBA page."
  type        = string
  default     = "Agent"
}

variable "request_lifespan_seconds" {
  description = "How long the customer can approve a request. null keeps the authenticator's default."
  type        = number
  default     = null
}

variable "client_secret" {
  description = "Secret of the client ciba."
  type        = string
  sensitive   = true
}

variable "redirect_uris" {
  description = "Valid redirect URIs of the client ciba."
  type        = list(string)
}

variable "users" {
  description = "Users to create, e.g. test users of a local environment. agent = true puts the user into the agent group."
  type = list(object({
    username   = string
    first_name = string
    last_name  = string
    email      = string
    password   = string
    agent      = bool
  }))
  default = []
}
