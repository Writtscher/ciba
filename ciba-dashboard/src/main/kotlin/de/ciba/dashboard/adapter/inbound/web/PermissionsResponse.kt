package de.ciba.dashboard.adapter.inbound.web

data class PermissionsResponse(
    val permissions: List<String>,
    val userId: String,
)
