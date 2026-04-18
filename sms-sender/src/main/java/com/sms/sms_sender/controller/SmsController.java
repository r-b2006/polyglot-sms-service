package com.sms.sms_sender.controller;

import com.sms.sms_sender.model.SmsRequest;
import com.sms.sms_sender.model.SmsResponse;
import com.sms.sms_sender.service.SmsService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/v1/sms")
public class SmsController {

    private static final Logger log = LoggerFactory.getLogger(SmsController.class);

    private final SmsService smsService;

    public SmsController(SmsService smsService) {
        this.smsService = smsService;
    }

    @PostMapping("/send")
    public ResponseEntity<SmsResponse> sendSms(
            @RequestBody SmsRequest request) {

        log.info(">>> [API] Received SMS request for userId: {}", request.getUserId());

        // Validate request
        if (request.getUserId() == null || request.getPhoneNumber() == null || request.getMessage() == null) {
            return ResponseEntity.badRequest().body(new SmsResponse("ERROR", "userId, phoneNumber and message are required!"));
        }

        SmsResponse response = smsService.sendSms(request);

        // Return appropriate HTTP status
        switch (response.getStatus()) {
            case "BLOCKED":
                return ResponseEntity.status(403).body(response);
            case "ERROR":
                return ResponseEntity.status(500).body(response);
            default:
                return ResponseEntity.ok(response);
        }
    }
}
