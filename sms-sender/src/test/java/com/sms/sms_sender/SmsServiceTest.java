package com.sms.sms_sender;

import com.sms.sms_sender.kafka.SmsKafkaProducer;
import com.sms.sms_sender.mock.VendorMockService;
import com.sms.sms_sender.model.SmsRequest;
import com.sms.sms_sender.model.SmsResponse;
import com.sms.sms_sender.redis.BlockListService;
import com.sms.sms_sender.service.SmsService;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.web.client.RestTemplate;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class SmsServiceTest {

    @Mock
    private BlockListService blockListService;

    @Mock
    private VendorMockService vendorMockService;

    @Mock
    private SmsKafkaProducer kafkaProducer;

    @Mock
    private RestTemplate restTemplate;

    @InjectMocks
    private SmsService smsService;

    // Test 1: Blocked user
    @Test
    void testBlockedUserReturnsBLOCKED() {
        SmsRequest request = new SmsRequest();
        request.setUserId("user1");
        request.setPhoneNumber("9999999999");
        request.setMessage("Hello");

        when(blockListService.isBlocked("user1")).thenReturn(true);

        SmsResponse response = smsService.sendSms(request);

        assertEquals("BLOCKED", response.getStatus());
        verify(vendorMockService, never()).sendSms(any(), any());
        verify(kafkaProducer, never()).publishSmsEvent(any());
    }

    // Test 2: Successful SMS
    @Test
    void testSuccessfulSmsSend() {
        SmsRequest request = new SmsRequest();
        request.setUserId("user2");
        request.setPhoneNumber("8888888888");
        request.setMessage("Test");

        when(blockListService.isBlocked("user2")).thenReturn(false);
        when(vendorMockService.sendSms(any(), any())).thenReturn("SUCCESS");

        SmsResponse response = smsService.sendSms(request);

        assertEquals("SUCCESS", response.getStatus());
        verify(kafkaProducer, times(1)).publishSmsEvent(any());
    }

    // Test 3: Failed SMS
    @Test
    void testFailedSmsSend() {
        SmsRequest request = new SmsRequest();
        request.setUserId("user3");
        request.setPhoneNumber("7777777777");
        request.setMessage("Test");

        when(blockListService.isBlocked("user3")).thenReturn(false);
        when(vendorMockService.sendSms(any(), any())).thenReturn("FAIL");

        SmsResponse response = smsService.sendSms(request);

        assertEquals("FAIL", response.getStatus());
        verify(kafkaProducer, times(1)).publishSmsEvent(any());
    }

    // Test 4: Vendor fails
    @Test
    void testVendorFailureReturnsError() {
        SmsRequest request = new SmsRequest();
        request.setUserId("user4");
        request.setPhoneNumber("6666666666");
        request.setMessage("Test");

        when(blockListService.isBlocked("user4")).thenReturn(false);
        when(vendorMockService.sendSms(any(), any())).thenThrow(new RuntimeException("Vendor down!"));

        SmsResponse response = smsService.sendSms(request);

        assertEquals("ERROR", response.getStatus());
        verify(kafkaProducer, never()).publishSmsEvent(any());
    }
}
