package com.sms.sms_sender.kafka;

import org.apache.kafka.clients.admin.NewTopic;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.beans.factory.annotation.Value;

@Configuration
public class KafkaConfig {

    @Value("${kafka.topic.sms}")
    private String topic;

    @Bean
    public NewTopic smsTopic() {
        return new NewTopic(topic, 1, (short) 1);
    }

}
