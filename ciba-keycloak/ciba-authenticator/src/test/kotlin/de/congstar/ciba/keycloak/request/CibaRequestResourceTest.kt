package de.congstar.ciba.keycloak.request

import io.kotest.matchers.shouldBe
import io.mockk.every
import io.mockk.mockk
import io.mockk.verify
import org.junit.jupiter.api.BeforeEach
import org.junit.jupiter.api.Test
import org.keycloak.models.UserModel

class CibaRequestResourceTest {

    private val customer = mockk<UserModel>()
    private val store = mockk<CibaRequestStore>()
    private var authenticatedUser: UserModel? = customer
    private val resource = CibaRequestResource({ authenticatedUser }, store)

    @BeforeEach
    fun setUp() {
        every { customer.id } returns CUSTOMER_ID
        every { store.get(REQUEST_ID) } returns request
        every { store.findPendingByCustomer(CUSTOMER_ID) } returns request
        every { store.decide(REQUEST_ID, any()) } answers { request.copy(status = secondArg()) }
    }

    @Test
    fun `pendingRequests returns the pending request of the customer`() {
        // when
        val response = resource.pendingRequests()

        // then
        response.status shouldBe 200
        response.entity shouldBe listOf(PendingCibaRequest(REQUEST_ID, "max.mustermann.agent", 1_000, 301_000))
    }

    @Test
    fun `pendingRequests returns an empty list when nothing is pending`() {
        // given
        every { store.findPendingByCustomer(CUSTOMER_ID) } returns null

        // when / then
        resource.pendingRequests().entity shouldBe emptyList<PendingCibaRequest>()
    }

    @Test
    fun `pendingRequests rejects a call without a valid token`() {
        // given
        authenticatedUser = null

        // when / then
        resource.pendingRequests().status shouldBe 401
    }

    @Test
    fun `approve approves the request of the customer`() {
        // when
        val response = resource.approve(REQUEST_ID)

        // then
        response.status shouldBe 204
        verify { store.decide(REQUEST_ID, CibaRequestStatus.APPROVED) }
    }

    @Test
    fun `deny denies the request of the customer`() {
        // when
        val response = resource.deny(REQUEST_ID)

        // then
        response.status shouldBe 204
        verify { store.decide(REQUEST_ID, CibaRequestStatus.DENIED) }
    }

    @Test
    fun `approve rejects the request of another customer`() {
        // given
        every { store.get(REQUEST_ID) } returns request.copy(customerUserId = "another-customer-id")

        // when
        val response = resource.approve(REQUEST_ID)

        // then
        response.status shouldBe 404
        verify(exactly = 0) { store.decide(any(), any()) }
    }

    @Test
    fun `approve returns not found for an unknown or decided request`() {
        // given
        every { store.decide(REQUEST_ID, any()) } returns null

        // when / then
        resource.approve(REQUEST_ID).status shouldBe 404
    }

    @Test
    fun `approve rejects a call without a valid token`() {
        // given
        authenticatedUser = null

        // when / then
        resource.approve(REQUEST_ID).status shouldBe 401
        verify(exactly = 0) { store.decide(any(), any()) }
    }

    private companion object {
        const val REQUEST_ID = "a-request-id"
        const val CUSTOMER_ID = "a-customer-id"

        val request =
            CibaRequest(
                id = REQUEST_ID,
                agentUsername = "max.mustermann.agent",
                customerUserId = CUSTOMER_ID,
                customerUsername = "max.mustermann",
                status = CibaRequestStatus.PENDING,
                createdAt = 1_000,
                expiresAt = 301_000,
            )
    }
}
