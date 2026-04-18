package com.sms.sms_sender.redis;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.data.redis.core.RedisTemplate; //for redisTemplate
import org.springframework.stereotype.Service;

@Service
public class BlockListService {
    private static final Logger log = LoggerFactory.getLogger(BlockListService.class);

    private final RedisTemplate<String, String> redisTemplate;

    public BlockListService(RedisTemplate<String, String> redisTemplate) {
        this.redisTemplate = redisTemplate;
    }

    public boolean isBlocked(String userId) {
        try {
            Boolean blocked = redisTemplate.hasKey("blocked:" + userId);
            boolean result = Boolean.TRUE.equals(blocked);
            log.info(">>> [REDIS] User {} blocked status: {}", userId, result);
            return result;
        } catch (Exception e) {
            log.error(">>> [REDIS] Error checking block list: {}", e.getMessage());
            return false;
        }
    }

    public void blockUser(String userId) {
        try {
            redisTemplate.opsForValue().set("blocked:" + userId, "true");
            log.info(">>> [REDIS] User {} has been blocked", userId);
        } catch (Exception e) {
            log.error(">>> [REDIS] Error blocking user: {}", e.getMessage());
        }
    }


}
