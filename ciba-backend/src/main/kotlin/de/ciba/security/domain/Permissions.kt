package de.ciba.security.domain

import java.io.Serializable

data class Permissions(
    val permissions: List<String>,
    val userId: String,
) : Serializable
