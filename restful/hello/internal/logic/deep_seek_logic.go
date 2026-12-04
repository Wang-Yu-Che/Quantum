package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

const deepSeekURL = "https://api.deepseek.com/chat/completions"

var deepSeekClient = &http.Client{Timeout: 10 * time.Minute}

func ProxyDeepSeek(ctx context.Context, authorization string, body []byte) (*http.Response, int, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		logx.WithContext(ctx).Errorf("invalid json: %v", err)
		return nil, http.StatusBadRequest, errors.New("invalid json")
	}
	if payload == nil {
		return nil, http.StatusBadRequest, errors.New("invalid json")
	}
	payload["model"] = "deepseek-chat"

	newBody, err := json.Marshal(payload)
	if err != nil {
		logx.WithContext(ctx).Errorf("marshal failed: %v", err)
		return nil, http.StatusInternalServerError, errors.New("marshal failed")
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		deepSeekURL,
		bytes.NewReader(newBody),
	)
	if err != nil {
		logx.WithContext(ctx).Errorf("create request failed: %v", err)
		return nil, http.StatusInternalServerError, errors.New("create request failed")
	}

	req.Header.Set("Authorization", authorization)
	req.Header.Set("Content-Type", "application/json")

	resp, err := deepSeekClient.Do(req)
	if err != nil {
		logx.WithContext(ctx).Errorf("upstream error: %v", err)
		return nil, http.StatusBadGateway, errors.New("upstream error")
	}

	return resp, 0, nil
}
