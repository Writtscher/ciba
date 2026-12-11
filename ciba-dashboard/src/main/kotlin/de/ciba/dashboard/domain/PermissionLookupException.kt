package de.ciba.dashboard.domain

/**
 * The permissions of a user could not be read; [reason] tells whether the request was invalid,
 * the permission service was unreachable or it failed.
 */
class PermissionLookupException(
    message: String,
    cause: Throwable?,
    val reason: Reason,
) : RuntimeException(message, cause) {
    enum class Reason {
        INVALID_REQUEST,
        UNAVAILABLE,
        FAILED,
    }
}
