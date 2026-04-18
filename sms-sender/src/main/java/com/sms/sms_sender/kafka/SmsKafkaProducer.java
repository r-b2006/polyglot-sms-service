package com.sms.sms_sender.kafka;

import com.sms.sms_sender.model.SmsEvent; //imported another java class
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.kafka.support.SendResult;
import org.springframework.stereotype.Service;

import java.util.concurrent.CompletableFuture;

@Service
public class SmsKafkaProducer {

    private static final Logger log = LoggerFactory.getLogger(SmsKafkaProducer.class);

    private final KafkaTemplate<String, SmsEvent> kafkaTemplate;

    @Value("${kafka.topic.sms}")
    private String topic;

    //SmsEvent is used to get the event, key:value pair is present in the template....
    public SmsKafkaProducer(KafkaTemplate<String, SmsEvent> kafkaTemplate) {
        this.kafkaTemplate = kafkaTemplate;
    }

    public void publishSmsEvent(SmsEvent event) {
        log.info(">>> [KAFKA] Publishing event for userId: {}", event.getUserId());

        //this will tell once event published, no need to pause other things....
        CompletableFuture<SendResult<String, SmsEvent>> future = kafkaTemplate.send(topic, event.getUserId(), event);

        future.whenComplete((result, ex) -> {
            if (ex == null) {
                log.info(">>> [KAFKA] Event published successfully " +
                        "for userId: {}", event.getUserId());
            } else {
                log.error(">>> [KAFKA] Failed to publish event: {}",
                        ex.getMessage());
            }
        });
    }

}
