package de.ciba.backend.event.config

import de.ciba.backend.event.StoreUserEventUseCase
import de.ciba.backend.event.adapter.inbound.nats.NatsUserEventConsumer
import de.ciba.backend.event.adapter.inbound.nats.UserEventMessageHandler
import org.springframework.boot.autoconfigure.condition.ConditionalOnBooleanProperty
import org.springframework.boot.context.properties.EnableConfigurationProperties
import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import tools.jackson.databind.json.JsonMapper

@Configuration
@EnableConfigurationProperties(EventConsumerProperties::class)
@ConditionalOnBooleanProperty("ciba.events.consumer.enabled")
class NatsConsumerConfig {
    @Bean
    fun natsUserEventConsumer(
        jsonMapper: JsonMapper,
        properties: EventConsumerProperties,
        storeUserEventUseCase: StoreUserEventUseCase,
    ) = NatsUserEventConsumer(
        url = properties.url,
        stream = properties.stream,
        consumerName = properties.name,
        handler = UserEventMessageHandler(jsonMapper, storeUserEventUseCase),
    )
}
