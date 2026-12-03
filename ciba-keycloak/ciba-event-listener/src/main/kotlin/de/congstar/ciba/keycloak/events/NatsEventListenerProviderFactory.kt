package de.congstar.ciba.keycloak.events

import io.nats.client.Connection
import io.nats.client.ConnectionListener
import io.nats.client.Nats
import io.nats.client.Options
import io.nats.client.api.StorageType
import io.nats.client.api.StreamConfiguration
import org.jboss.logging.Logger
import org.keycloak.Config
import org.keycloak.events.EventListenerProvider
import org.keycloak.events.EventListenerProviderFactory
import org.keycloak.models.KeycloakSession
import org.keycloak.models.KeycloakSessionFactory
import org.keycloak.provider.ProviderConfigProperty
import org.keycloak.provider.ProviderConfigurationBuilder

/**
 * Event listener `ciba-nats`: holds one NATS connection for the whole Keycloak node. Keycloak
 * starts even when NATS is down; the client keeps reconnecting and creates the stream once it
 * is connected.
 */
class NatsEventListenerProviderFactory : EventListenerProviderFactory {
    private lateinit var connection: Connection
    private lateinit var messages: UserEventMessages
    private lateinit var publisher: EventPublisher
    private lateinit var streamName: String
    private lateinit var subjectPrefix: String
    private lateinit var url: String

    override fun create(session: KeycloakSession): EventListenerProvider =
        NatsEventListenerProvider(messages, publisher, session.transactionManager)

    override fun init(config: Config.Scope) {
        url = config.get(URL, DEFAULT_URL)
        streamName = config.get(STREAM, DEFAULT_STREAM)
        subjectPrefix = config.get(SUBJECT_PREFIX, DEFAULT_SUBJECT_PREFIX)
        messages = UserEventMessages(subjectPrefix)
    }

    override fun postInit(factory: KeycloakSessionFactory) {
        val options = Options
            .builder()
            .server(url)
            .maxReconnects(-1)
            .connectionListener(::onConnectionEvent)
            .build()
        connection = Nats.connectReconnectOnConnect(options)
        publisher = NatsEventPublisher(connection.jetStream())
    }

    override fun close() {
        if (::connection.isInitialized) connection.close()
    }

    override fun getId(): String = PROVIDER_ID

    override fun getConfigMetadata(): List<ProviderConfigProperty> =
        ProviderConfigurationBuilder
            .create()
            .property()
            .name(URL)
            .type(ProviderConfigProperty.STRING_TYPE)
            .helpText("NATS server URL")
            .defaultValue(DEFAULT_URL)
            .add()
            .property()
            .name(STREAM)
            .type(ProviderConfigProperty.STRING_TYPE)
            .helpText("JetStream stream for the events, created if missing")
            .defaultValue(DEFAULT_STREAM)
            .add()
            .property()
            .name(SUBJECT_PREFIX)
            .type(ProviderConfigProperty.STRING_TYPE)
            .helpText("Prefix of the event subjects; the stream captures <prefix>.>")
            .defaultValue(DEFAULT_SUBJECT_PREFIX)
            .add()
            .build()

    companion object {
        const val PROVIDER_ID = "ciba-nats"
        const val URL = "url"
        const val STREAM = "stream"
        const val SUBJECT_PREFIX = "subject-prefix"
        const val DEFAULT_URL = "nats://localhost:4222"
        const val DEFAULT_STREAM = "KEYCLOAK_EVENTS"
        const val DEFAULT_SUBJECT_PREFIX = "keycloak.event"

        private val log: Logger = Logger.getLogger(NatsEventListenerProviderFactory::class.java)
    }

    private fun onConnectionEvent(connection: Connection, type: ConnectionListener.Events) {
        log.infof("NATS connection event: [%s], url: [%s]", type, url)
        if (type == ConnectionListener.Events.CONNECTED || type == ConnectionListener.Events.RECONNECTED) {
            ensureStream(connection)
        }
    }

    // addStream is idempotent for an identical configuration; a differing existing stream is kept.
    private fun ensureStream(connection: Connection) {
        try {
            val stream = StreamConfiguration
                .builder()
                .name(streamName)
                .subjects("$subjectPrefix.>")
                .storageType(StorageType.File)
                .build()
            connection
                .jetStreamManagement()
                .addStream(stream)
        } catch (e: Exception) {
            log.warnf(e, "JetStream stream not created, stream: [%s]", streamName)
        }
    }
}
