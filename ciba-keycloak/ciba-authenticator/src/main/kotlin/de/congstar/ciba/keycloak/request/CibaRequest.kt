package de.congstar.ciba.keycloak.request

/**
 * Request of an agent to log in as a customer. The customer approves or denies it;
 * [id] is the state that links the agent's login flow to the customer's decision.
 */
data class CibaRequest(
    val id: String,
    val agentUsername: String,
    val customerUserId: String,
    val customerUsername: String,
    val status: CibaRequestStatus,
    val createdAt: Long,
    val expiresAt: Long,
) {
    fun toMap(): Map<String, String> =
        mapOf(
            ID to id,
            AGENT_USERNAME to agentUsername,
            CUSTOMER_USER_ID to customerUserId,
            CUSTOMER_USERNAME to customerUsername,
            STATUS to status.name,
            CREATED_AT to createdAt.toString(),
            EXPIRES_AT to expiresAt.toString(),
        )

    companion object {
        private const val ID = "id"
        private const val AGENT_USERNAME = "agentUsername"
        private const val CUSTOMER_USER_ID = "customerUserId"
        private const val CUSTOMER_USERNAME = "customerUsername"
        private const val STATUS = "status"
        private const val CREATED_AT = "createdAt"
        private const val EXPIRES_AT = "expiresAt"

        fun fromMap(map: Map<String, String>): CibaRequest =
            CibaRequest(
                id = map.getValue(ID),
                agentUsername = map.getValue(AGENT_USERNAME),
                customerUserId = map.getValue(CUSTOMER_USER_ID),
                customerUsername = map.getValue(CUSTOMER_USERNAME),
                status = CibaRequestStatus.valueOf(map.getValue(STATUS)),
                createdAt = map.getValue(CREATED_AT).toLong(),
                expiresAt = map.getValue(EXPIRES_AT).toLong(),
            )
    }
}

enum class CibaRequestStatus {
    PENDING,
    APPROVED,
    DENIED,
}
