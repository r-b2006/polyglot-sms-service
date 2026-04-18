package com.sms.sms_sender.model;

import jakarta.validation.constraints.NotBlank;
import lombok.Data;

@Data
public class SmsRequest {
    //info which user has to send to our API
    @NotBlank(message = "userId is required")
    private String userId;

    @NotBlank(message = "phoneNumber is required")
    private String phoneNumber;

    @NotBlank(message = "message is required")
    private String message;

}
