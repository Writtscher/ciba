package de.congstar.ciba.keycloak.request

import jakarta.ws.rs.GET
import jakarta.ws.rs.POST
import jakarta.ws.rs.Path
import jakarta.ws.rs.PathParam
import jakarta.ws.rs.Produces
import jakarta.ws.rs.core.MediaType
import jakarta.ws.rs.core.Response
import org.keycloak.models.UserModel

/**
 * REST API for the customer: lists the customer's pending request and approves or denies it.
 * [authenticate] returns the customer of the bearer token, or null without a valid token.
 */
class CibaRequestResource(
    private val authenticate: () -> UserModel?,
    private val store: CibaRequestStore,
) {
    @GET
    @Path("requests")
    @Produces(MediaType.APPLICATION_JSON)
    fun pendingRequests(): Response {
        val customer = authenticate() ?: return unauthorized()
        val requests = listOfNotNull(store.findPendingByCustomer(customer.id)).map(PendingCibaRequest::of)
        return Response.ok(requests).build()
    }

    @POST
    @Path("requests/{id}/approve")
    fun approve(
        @PathParam("id") id: String,
    ): Response = decide(id, CibaRequestStatus.APPROVED)

    @POST
    @Path("requests/{id}/deny")
    fun deny(
        @PathParam("id") id: String,
    ): Response = decide(id, CibaRequestStatus.DENIED)

    private fun decide(
        id: String,
        status: CibaRequestStatus,
    ): Response {
        val customer = authenticate() ?: return unauthorized()
        store.get(id)?.takeIf { it.customerUserId == customer.id } ?: return notFound()
        store.decide(id, status) ?: return notFound()
        return Response.noContent().build()
    }

    private fun unauthorized() = Response.status(Response.Status.UNAUTHORIZED).build()

    private fun notFound() = Response.status(Response.Status.NOT_FOUND).build()
}

data class PendingCibaRequest(
    val id: String,
    val agentUsername: String,
    val createdAt: Long,
    val expiresAt: Long,
) {
    companion object {
        fun of(request: CibaRequest) =
            PendingCibaRequest(
                id = request.id,
                agentUsername = request.agentUsername,
                createdAt = request.createdAt,
                expiresAt = request.expiresAt,
            )
    }
}
