package de.ciba.event.config

import org.springframework.context.annotation.Bean
import org.springframework.context.annotation.Configuration
import java.time.Clock

@Configuration
class EventConfig {
    @Bean
    fun clock(): Clock = Clock.systemUTC()
}
