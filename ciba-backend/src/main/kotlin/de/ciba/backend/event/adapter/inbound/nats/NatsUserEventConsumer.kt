package de.ciba.backend.event.adapter.inbound.nats

import io.github.oshai.kotlinlogging.KotlinLogging
import io.nats.client.Connection
import io.nats.client.ConsumerContext
import io.nats.client.MessageConsumer
import io.nats.client.Nats
import io.nats.client.Options
import io.nats.client.api.AckPolicy
import io.nats.client.api.ConsumerConfiguration
import io.nats.client.api.DeliverPolicy
import org.springframework.context.SmartLifecycle
import java.time.Duration
import java.util.concurrent.TimeUnit

/**
 * Reads the Keycloak user events through a durable JetStream consumer, so after a restart it
 * continues where it stopped. NATS or the stream missing at start does not stop the app: the
 * client reconnects, and the consumer is set up as soon as the stream exists.
 */
class NatsUserEventConsumer(
    private val url: String,
    private val stream: String,
    private val consumerName: String,
    private val handler: UserEventMessageHandler,
) : SmartLifecycle {
    @Volatile
    private var running = false

    @Volatile
    private var connection: Connection? = null

    @Volatile
    private var messageConsumer: MessageConsumer? = null
    private var setUpThread: Thread? = null

    override fun start() {
        running = true
        setUpThread = Thread.ofVirtual().name("nats-user-event-consumer").start(::consume)
    }

    override fun stop() {
        running = false
        setUpThread?.interrupt()
        messageConsumer?.stop()
        connection?.let(::drainOrClose)
        log.info { "NATS consumer stopped" }
    }

    override fun isRunning() = running

    /** Drain can throw on a closed or reconnecting connection; then the connection is closed at once. */
    private fun drainOrClose(conn: Connection) {
        try {
            conn.drain(DRAIN_TIMEOUT).get(DRAIN_TIMEOUT.toMillis(), TimeUnit.MILLISECONDS)
        } catch (e: Exception) {
            log.warn(e) { "NATS connection could not be drained, closing it" }
            if (e is InterruptedException) Thread.currentThread().interrupt()
            conn.close()
        }
    }

    private fun consume() {
        try {
            connectAndConsume()
        } catch (_: InterruptedException) {
            Thread.currentThread().interrupt()
        } catch (e: Exception) {
            log.error(e) { "NATS consumer [$consumerName] could not be started, no user events are read" }
        }
    }

    /**
     * After each resource is created, [running] is checked again: [stop] may have run before the
     * resource was assigned and then could not release it.
     */
    private fun connectAndConsume() {
        val options = Options.builder()
            .server(url)
            .connectionName("ciba-backend")
            .maxReconnects(-1)
            .build()
        val conn = Nats.connectReconnectOnConnect(options)
        connection = conn
        if (!running) {
            conn.close()
            return
        }
        val context = retryUntilSetUp(RETRY_INTERVAL, { running }, Thread::sleep) { setUpConsumer(conn) } ?: return
        val started = context.consume(handler::handle)
        messageConsumer = started
        if (!running) {
            started.stop()
            conn.close()
            return
        }
        log.info { "NATS consumer [$consumerName] on stream [$stream] started" }
    }

    private fun setUpConsumer(conn: Connection): ConsumerContext {
        val config = ConsumerConfiguration.builder()
            .durable(consumerName)
            .filterSubject(USER_EVENT_SUBJECTS)
            .ackPolicy(AckPolicy.Explicit)
            .deliverPolicy(DeliverPolicy.All)
            .build()
        conn.jetStreamManagement().addOrUpdateConsumer(stream, config)
        return conn.getConsumerContext(stream, consumerName)
    }

    private companion object {
        const val USER_EVENT_SUBJECTS = "keycloak.event.user.>"
        val RETRY_INTERVAL: Duration = Duration.ofSeconds(5)
        val DRAIN_TIMEOUT: Duration = Duration.ofSeconds(10)
        val log = KotlinLogging.logger {}
    }
}

/** Calls [setUp] until it succeeds, waiting [retryInterval] between tries; null once [isRunning] is false. */
internal fun <T> retryUntilSetUp(
    retryInterval: Duration,
    isRunning: () -> Boolean,
    sleep: (Duration) -> Unit,
    setUp: () -> T,
): T? {
    while (isRunning()) {
        try {
            return setUp()
        } catch (e: Exception) {
            KotlinLogging.logger {}.warn { "NATS consumer not set up, retrying in [$retryInterval]: ${e.message}" }
            try {
                sleep(retryInterval)
            } catch (_: InterruptedException) {
                return null
            }
        }
    }
    return null
}
