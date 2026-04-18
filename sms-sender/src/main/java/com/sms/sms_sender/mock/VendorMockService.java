package com.sms.sms_sender.mock;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import java.util.Random;

@Service
public class VendorMockService {

    private static final Logger log = LoggerFactory.getLogger(VendorMockService.class);

    private final Random random = new Random();

    public String sendSms(String phoneNumber, String message) {
        log.info(">>> [MOCK VENDOR] Sending SMS to: {}", phoneNumber);
        boolean success = random.nextInt(10) < 8;
        String status = success ? "SUCCESS" : "FAIL";
        log.info(">>> [MOCK VENDOR] Result: {}", status);
        return status; //status returned as string....
    }

}

