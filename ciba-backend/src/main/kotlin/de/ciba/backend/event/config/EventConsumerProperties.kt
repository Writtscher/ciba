package de.ciba.backend.event.config

import org.springframework.boot.context.properties.ConfigurationProperties

@ConfigurationProperties("ciba.events.consumer")
data class EventConsumerProperties(
    val enabled: Boolean,
    val name: String,
    val stream: String,
    val url: String,
)
