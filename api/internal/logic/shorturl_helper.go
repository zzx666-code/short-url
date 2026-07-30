package logic

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"

	"shorturl_service/api/internal/types"
	"shorturl_service/api/model"
)

const (
	shortURLStatusActive   = 1
	shortURLStatusDisabled = 2

	expireTypePermanent = "permanent"
	expireType7Days     = "7d"
	expireTypeCustom    = "custom"
)

var (
	ErrShortURLNotFound = errors.New("短链不存在")
	ErrShortURLExpired  = errors.New("短链已过期")
	ErrShortURLDisabled = errors.New("短链已被禁用")
)

func buildConvertResponse(shortDomain string, record *model.ShortUrlMap) *types.ConvertResponse {
	resp := &types.ConvertResponse{
		ShortUrl: strings.TrimRight(shortDomain, "/") + "/" + record.Surl.String,
		Status:   shortURLStatusText(record),
	}
	if record.ExpireAt.Valid {
		resp.ExpireAt = record.ExpireAt.Time.Format(time.RFC3339)
	}
	return resp
}

func shortURLStatusText(record *model.ShortUrlMap) string {
	if record.Status == shortURLStatusDisabled {
		return "disabled"
	}
	if isShortURLExpired(record, time.Now()) {
		return "expired"
	}
	return "active"
}

func isShortURLExpired(record *model.ShortUrlMap, now time.Time) bool {
	return record.ExpireAt.Valid && !now.Before(record.ExpireAt.Time)
}

func resolveExpireAt(req *types.ConvertRequest, now time.Time) (sql.NullTime, error) {
	switch strings.TrimSpace(req.ExpireType) {
	case "", expireTypePermanent:
		return sql.NullTime{}, nil
	case expireType7Days:
		return sql.NullTime{Time: now.Add(7 * 24 * time.Hour), Valid: true}, nil
	case expireTypeCustom:
		if strings.TrimSpace(req.ExpireAt) == "" {
			return sql.NullTime{}, errors.New("自定义过期时间不能为空")
		}
		expireAt, err := parseExpireAt(req.ExpireAt)
		if err != nil {
			return sql.NullTime{}, err
		}
		if !expireAt.After(now) {
			return sql.NullTime{}, errors.New("自定义过期时间必须晚于当前时间")
		}
		return sql.NullTime{Time: expireAt, Valid: true}, nil
	default:
		return sql.NullTime{}, fmt.Errorf("不支持的 expireType: %s", req.ExpireType)
	}
}

func parseExpireAt(raw string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("过期时间格式错误，支持 RFC3339 或 yyyy-mm-ddThh:mm")
}

func normalizeShortURL(raw string) string {
	input := strings.TrimSpace(raw)
	if input == "" {
		return ""
	}
	if parsed, err := url.Parse(input); err == nil && parsed.Host != "" {
		return path.Base(strings.TrimRight(parsed.Path, "/"))
	}
	return path.Base(strings.TrimRight(input, "/"))
}
