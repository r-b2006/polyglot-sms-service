package com.sms.sms_sender.model;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@AllArgsConstructor
@NoArgsConstructor
public class SmsEvent {
    //format of SmsEvent after coming from mock vendor
    private String userId;
    private String phoneNumber;
    private String message;
    private String status;
    private String timestamp;

}
