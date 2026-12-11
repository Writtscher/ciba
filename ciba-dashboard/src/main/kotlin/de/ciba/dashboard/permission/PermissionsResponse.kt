package de.ciba.dashboard.permission

data class PermissionsResponse(
    val permissions: List<String>,
    val userId: String,
)
