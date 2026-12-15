package de.ciba.backend.dashboard.adapter.inbound.web

data class MeResponse(
    val email: String,
    val firstName: String,
    val id: String,
    val lastName: String,
    val permissions: List<String>,
    val username: String,
)
