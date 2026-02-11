package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"tg-bot/internal/modes"
	"tg-bot/internal/redis"
)

const (
	company_info = "company:info"
)

func SetCompanyInfo(ctx context.Context, data *modes.CompanyInfo) error {
	temp, err := json.Marshal(data)
	if err != nil {
		return err
	}
	err = redis.Redis.HSet(ctx, company_info, fmt.Sprintf("%d", data.Id), string(temp)).Err()
	if err != nil {
		return err
	}
	return nil
}

func GetCompanyInfo(ctx context.Context, id int64) (*modes.CompanyInfo, error) {
	temp, err := redis.Redis.HGet(ctx, company_info, fmt.Sprintf("%d", id)).Result()
	if err != nil {
		return nil, err
	}
	var m modes.CompanyInfo
	err = json.Unmarshal([]byte(temp), &m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}
