package com.sms.sms_sender.service;

import com.sms.sms_sender.kafka.SmsKafkaProducer;
import com.sms.sms_sender.mock.VendorMockService;
import com.sms.sms_sender.model.SmsEvent;
import com.sms.sms_sender.model.SmsRequest;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import com.sms.sms_sender.model.SmsResponse;
import com.sms.sms_sender.redis.BlockListService;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Service;
import org.springframework.web.client.RestTemplate;
import java.time.Instant;

@Service
public class SmsService {

    private static final Logger log = LoggerFactory.getLogger(SmsService.class);

    private final BlockListService blockListService;
    private final VendorMockService vendorMockService;
    private final SmsKafkaProducer kafkaProducer;
    private final RestTemplate restTemplate;

    @Value("${go.service.url}")
    private String goServiceUrl;

    public SmsService(BlockListService blockListService, VendorMockService vendorMockService, SmsKafkaProducer kafkaProducer, RestTemplate restTemplate) {
        this.blockListService = blockListService;
        this.vendorMockService = vendorMockService;
        this.kafkaProducer = kafkaProducer;
        this.restTemplate = restTemplate;
    }

    public SmsResponse sendSms(SmsRequest request) {
        try {
            //checking redis blocklist
            if (blockListService.isBlocked(request.getUserId())) {
                log.warn(">>> [BLOCKED] User {} is blocked!", request.getUserId());
                return new SmsResponse("BLOCKED", "User is blocked from sending SMS");
            }

            //calling mock 3rdP vendor
            String vendorStatus;
            try {
                vendorStatus = vendorMockService.sendSms( //calling sendSms function...
                        request.getPhoneNumber(),
                        request.getMessage()
                );
            } catch(Exception e) {
                log.error(">>> [ERROR] Vendor call failed: {}", e.getMessage());
                return new SmsResponse("ERROR", "Vendor service unavailable");
            }

            //building SmsEvent
            SmsEvent event = new SmsEvent(
                 request.getUserId(),
                 request.getPhoneNumber(),
                 request.getMessage(),
                 vendorStatus,
                 Instant.now().toString()
            );

            //pushing to Kafka
            try {
                kafkaProducer.publishSmsEvent(event);
                log.info(">>> [KAFKA] Event pushed successfully");
            } catch (Exception e) {
                log.error(">>> [ERROR] Kafka push failed: {}", e.getMessage());
                return new SmsResponse("ERROR", "Failed to process SMS event");
            }

            // calling Go service via RestTemplate
            try {
                String goUrl = goServiceUrl
                        + "/v1/user/"
                        + request.getUserId()
                        + "/messages";
                log.info(">>> [REST] Calling Go service at: {}", goUrl);
                ResponseEntity<String> goResponse =
                        restTemplate.getForEntity(goUrl, String.class);
                log.info(">>> [REST] Go service responded with status: {}",
                        goResponse.getStatusCode());
            } catch (Exception e) {
                // Log but don't fail - Go service might not have processed the Kafka event yet
                log.warn(">>> [REST] Go service call failed: {}",
                        e.getMessage());
            }

            //returning response
            return new SmsResponse(vendorStatus, vendorStatus.equals("SUCCESS") ? "SMS Sent Successfully" : "SMS Sending Failed");
        }
        catch(Exception e) {
            log.error(">>> [ERROR] Unexpected error: {}", e.getMessage());
            return new SmsResponse("ERROR", "Unexpected error occurred");
        }

    }


}
