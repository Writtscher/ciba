package de.ciba.backend.permission

/** The permissions of a user could not be read or set, for example because the user id is blank. */
class PermissionLookupException(
    message: String,
    cause: Throwable? = null,
) : RuntimeException(message, cause)
