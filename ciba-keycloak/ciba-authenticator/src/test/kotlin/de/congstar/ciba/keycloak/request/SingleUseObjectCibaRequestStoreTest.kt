package de.congstar.ciba.keycloak.request

import io.kotest.matchers.nulls.shouldBeNull
import io.kotest.matchers.shouldBe
import org.junit.jupiter.api.Test
import org.keycloak.models.SingleUseObjectProvider

class SingleUseObjectCibaRequestStoreTest {

    private val objects = InMemorySingleUseObjects()
    private var now = 1_000L
    private val store = SingleUseObjectCibaRequestStore(objects) { now }

    @Test
    fun `create stores a pending request that expires after the lifespan`() {
        // when
        val request = store.create("agent", CUSTOMER_ID, "customer", 300)

        // then
        request.status shouldBe CibaRequestStatus.PENDING
        request.expiresAt shouldBe 301_000
        store.get(request.id) shouldBe request
        objects.lifespans["ciba-request:${request.id}"] shouldBe 300
    }

    @Test
    fun `get ignores an expired request`() {
        // given
        val request = store.create("agent", CUSTOMER_ID, "customer", 300)
        now = 301_000

        // when / then
        store.get(request.id).shouldBeNull()
    }

    @Test
    fun `findPendingByCustomer returns the latest request of the customer`() {
        // given
        val first = store.create("agent", CUSTOMER_ID, "customer", 300)
        val second = store.create("agent", CUSTOMER_ID, "customer", 300)

        // when / then
        store.findPendingByCustomer(CUSTOMER_ID) shouldBe second
        store.get(first.id).shouldBeNull()
    }

    @Test
    fun `findPendingByCustomer ignores a decided request`() {
        // given
        val request = store.create("agent", CUSTOMER_ID, "customer", 300)
        store.decide(request.id, CibaRequestStatus.APPROVED)

        // when / then
        store.findPendingByCustomer(CUSTOMER_ID).shouldBeNull()
    }

    @Test
    fun `decide stores the decision and keeps the expiry`() {
        // given
        val request = store.create("agent", CUSTOMER_ID, "customer", 300)
        now = 101_000

        // when
        val decided = store.decide(request.id, CibaRequestStatus.DENIED)

        // then
        decided?.status shouldBe CibaRequestStatus.DENIED
        store.get(request.id)?.status shouldBe CibaRequestStatus.DENIED
        objects.lifespans["ciba-request:${request.id}"] shouldBe 200
    }

    @Test
    fun `decide does not change a decided request`() {
        // given
        val request = store.create("agent", CUSTOMER_ID, "customer", 300)
        store.decide(request.id, CibaRequestStatus.DENIED)

        // when / then
        store.decide(request.id, CibaRequestStatus.APPROVED).shouldBeNull()
        store.get(request.id)?.status shouldBe CibaRequestStatus.DENIED
    }

    @Test
    fun `remove deletes the request and the customer index`() {
        // given
        val request = store.create("agent", CUSTOMER_ID, "customer", 300)

        // when
        store.remove(request.id)

        // then
        store.get(request.id).shouldBeNull()
        objects.contains("ciba-customer:$CUSTOMER_ID") shouldBe false
    }

    private class InMemorySingleUseObjects : SingleUseObjectProvider {
        val values = mutableMapOf<String, Map<String, String>>()
        val lifespans = mutableMapOf<String, Long>()

        override fun put(key: String, lifespanSeconds: Long, notes: Map<String, String>) {
            values[key] = notes
            lifespans[key] = lifespanSeconds
        }

        override fun get(key: String): Map<String, String>? = values[key]

        override fun remove(key: String): Map<String, String>? = values.remove(key)

        override fun replace(key: String, notes: Map<String, String>): Boolean =
            values.replace(key, notes) != null

        override fun putIfAbsent(key: String, lifespanInSeconds: Long): Boolean =
            values.putIfAbsent(key, emptyMap()) == null

        override fun contains(key: String): Boolean = key in values

        override fun close() = Unit
    }

    private companion object {
        const val CUSTOMER_ID = "a-customer-id"
    }
}
