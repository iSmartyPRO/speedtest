package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(redisURL string) (*RedisRepository, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &RedisRepository{client: client}, nil
}

func (r *RedisRepository) Close() error {
	return r.client.Close()
}

func (r *RedisRepository) SetRefreshToken(ctx context.Context, userID, token string, ttl time.Duration) error {
	return r.client.Set(ctx, "refresh:"+token, userID, ttl).Err()
}

func (r *RedisRepository) GetRefreshTokenUserID(ctx context.Context, token string) (string, error) {
	return r.client.Get(ctx, "refresh:"+token).Result()
}

func (r *RedisRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	return r.client.Del(ctx, "refresh:"+token).Err()
}

func (r *RedisRepository) BlacklistToken(ctx context.Context, token string, ttl time.Duration) error {
	return r.client.Set(ctx, "blacklist:"+token, "1", ttl).Err()
}

func (r *RedisRepository) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	n, err := r.client.Exists(ctx, "blacklist:"+token).Result()
	return n > 0, err
}

func (r *RedisRepository) IncrementLoginAttempts(ctx context.Context, key string, window time.Duration) (int64, error) {
	pipe := r.client.Pipeline()
	pipe.Incr(ctx, "login_attempts:"+key)
	pipe.Expire(ctx, "login_attempts:"+key, window)
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return cmds[0].(*redis.IntCmd).Val(), nil
}

func (r *RedisRepository) ResetLoginAttempts(ctx context.Context, key string) error {
	return r.client.Del(ctx, "login_attempts:"+key).Err()
}

func (r *RedisRepository) RateLimit(ctx context.Context, key string, max int, window time.Duration) (bool, error) {
	pipe := r.client.Pipeline()
	pipe.Incr(ctx, "rate:"+key)
	pipe.Expire(ctx, "rate:"+key, window)
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return false, err
	}
	count := cmds[0].(*redis.IntCmd).Val()
	return count <= int64(max), nil
}

func (r *RedisRepository) CacheGet(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, "cache:"+key).Result()
}

func (r *RedisRepository) CacheSet(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, "cache:"+key, value, ttl).Err()
}

func (r *RedisRepository) SetOTP(ctx context.Context, phone, code string, ttl time.Duration) error {
	return r.client.Set(ctx, "whatsapp_otp:"+phone, code, ttl).Err()
}

func (r *RedisRepository) GetOTP(ctx context.Context, phone string) (string, error) {
	return r.client.Get(ctx, "whatsapp_otp:"+phone).Result()
}

func (r *RedisRepository) DeleteOTP(ctx context.Context, phone string) error {
	return r.client.Del(ctx, "whatsapp_otp:"+phone).Err()
}

func (r *RedisRepository) IncrementOTPAttempts(ctx context.Context, phone string, window time.Duration) (int64, error) {
	pipe := r.client.Pipeline()
	pipe.Incr(ctx, "whatsapp_otp_attempts:"+phone)
	pipe.Expire(ctx, "whatsapp_otp_attempts:"+phone, window)
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return cmds[0].(*redis.IntCmd).Val(), nil
}

func (r *RedisRepository) ResetOTPAttempts(ctx context.Context, phone string) error {
	return r.client.Del(ctx, "whatsapp_otp_attempts:"+phone).Err()
}

func (r *RedisRepository) SetEmailOTP(ctx context.Context, email, code string, ttl time.Duration) error {
	return r.client.Set(ctx, "email_otp:"+email, code, ttl).Err()
}

func (r *RedisRepository) GetEmailOTP(ctx context.Context, email string) (string, error) {
	return r.client.Get(ctx, "email_otp:"+email).Result()
}

func (r *RedisRepository) DeleteEmailOTP(ctx context.Context, email string) error {
	return r.client.Del(ctx, "email_otp:"+email).Err()
}

func (r *RedisRepository) IncrementEmailOTPAttempts(ctx context.Context, email string, window time.Duration) (int64, error) {
	pipe := r.client.Pipeline()
	pipe.Incr(ctx, "email_otp_attempts:"+email)
	pipe.Expire(ctx, "email_otp_attempts:"+email, window)
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return cmds[0].(*redis.IntCmd).Val(), nil
}

func (r *RedisRepository) ResetEmailOTPAttempts(ctx context.Context, email string) error {
	return r.client.Del(ctx, "email_otp_attempts:"+email).Err()
}

func (r *RedisRepository) SetEmailMagicLink(ctx context.Context, token, email string, ttl time.Duration) error {
	return r.client.Set(ctx, "email_magic:"+token, email, ttl).Err()
}

func (r *RedisRepository) GetEmailMagicLink(ctx context.Context, token string) (string, error) {
	return r.client.Get(ctx, "email_magic:"+token).Result()
}

func (r *RedisRepository) DeleteEmailMagicLink(ctx context.Context, token string) error {
	return r.client.Del(ctx, "email_magic:"+token).Err()
}
