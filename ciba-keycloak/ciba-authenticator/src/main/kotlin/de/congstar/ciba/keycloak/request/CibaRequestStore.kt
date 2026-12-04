package de.congstar.ciba.keycloak.request

/**
 * Storage of [CibaRequest]s. A request disappears on its own when it expires.
 * A customer has at most one pending request; a new one replaces it.
 */
interface CibaRequestStore {
    fun create(
        agentUsername: String,
        customerUserId: String,
        customerUsername: String,
        lifespanSeconds: Long,
    ): CibaRequest

    /** @return the request, or null if it is unknown or expired. */
    fun get(id: String): CibaRequest?

    /** @return the pending request for the customer, or null if there is none. */
    fun findPendingByCustomer(customerUserId: String): CibaRequest?

    /** @return the decided request, or null if it is unknown, expired or no longer pending. */
    fun decide(
        id: String,
        status: CibaRequestStatus,
    ): CibaRequest?

    fun remove(id: String)
}
