package de.congstar.ciba.keycloak.request

import org.keycloak.models.SingleUseObjectProvider
import java.util.UUID

/**
 * [CibaRequestStore] in Keycloak's single-use object store (Infinispan). Requests are lost when
 * Keycloak restarts.
 */
class SingleUseObjectCibaRequestStore(
    private val objects: SingleUseObjectProvider,
    private val now: () -> Long = System::currentTimeMillis,
) : CibaRequestStore {
    override fun create(
        agentUsername: String,
        customerUserId: String,
        customerUsername: String,
        lifespanSeconds: Long,
    ): CibaRequest {
        findPendingByCustomer(customerUserId)?.let { remove(it.id) }

        val createdAt = now()
        val request =
            CibaRequest(
                id = UUID.randomUUID().toString(),
                agentUsername = agentUsername,
                customerUserId = customerUserId,
                customerUsername = customerUsername,
                status = CibaRequestStatus.PENDING,
                createdAt = createdAt,
                expiresAt = createdAt + lifespanSeconds * MILLIS_PER_SECOND,
            )
        objects.put(requestKey(request.id), lifespanSeconds, request.toMap())
        objects.remove(customerKey(customerUserId))
        objects.put(customerKey(customerUserId), lifespanSeconds, mapOf(REQUEST_ID to request.id))
        return request
    }

    override fun get(id: String): CibaRequest? =
        objects
            .get(requestKey(id))
            ?.let(CibaRequest::fromMap)
            ?.takeIf { it.expiresAt > now() }

    override fun findPendingByCustomer(customerUserId: String): CibaRequest? =
        objects
            .get(customerKey(customerUserId))
            ?.get(REQUEST_ID)
            ?.let(::get)
            ?.takeIf { it.status == CibaRequestStatus.PENDING }

    override fun decide(
        id: String,
        status: CibaRequestStatus,
    ): CibaRequest? {
        val request = get(id)?.takeIf { it.status == CibaRequestStatus.PENDING } ?: return null
        val decided = request.copy(status = status)
        // remove and put instead of replace, so the request keeps its expiry
        objects.remove(requestKey(id))
        objects.put(requestKey(id), remainingSeconds(decided), decided.toMap())
        return decided
    }

    override fun remove(id: String) {
        val request = objects.remove(requestKey(id))?.let(CibaRequest::fromMap) ?: return
        val customerKey = customerKey(request.customerUserId)
        if (objects.get(customerKey)?.get(REQUEST_ID) == id) {
            objects.remove(customerKey)
        }
    }

    private fun remainingSeconds(request: CibaRequest): Long =
        maxOf(1, (request.expiresAt - now() + MILLIS_PER_SECOND - 1) / MILLIS_PER_SECOND)

    private companion object {
        const val MILLIS_PER_SECOND = 1000L
        const val REQUEST_ID = "requestId"

        fun requestKey(id: String) = "ciba-request:$id"

        fun customerKey(customerUserId: String) = "ciba-customer:$customerUserId"
    }
}
