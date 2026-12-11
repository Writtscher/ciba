package de.ciba.dashboard.domain

data class Permissions(
    val permissions: List<String>,
    val userId: String,
)
