package de.ciba.backend.permission

import java.io.Serializable

/** The permissions of a user; serializable, because they are cached in Valkey. */
data class Permissions(
    val permissions: List<String>,
    val userId: String,
) : Serializable
