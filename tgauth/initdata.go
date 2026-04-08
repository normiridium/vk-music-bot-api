package tgauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strings"
)

func ValidateInitData(initData, botToken string) (map[string]any, error) {
	initData = strings.TrimSpace(initData)
	botToken = strings.Trim(strings.TrimSpace(botToken), "\"'")
	if initData == "" || botToken == "" {
		return nil, errors.New("initData or botToken is empty")
	}

	params, err := url.ParseQuery(initData)
	if err != nil {
		return nil, err
	}
	receivedHash := strings.TrimSpace(params.Get("hash"))
	if receivedHash == "" {
		return nil, errors.New("hash is missing")
	}
	params.Del("hash")
	params.Del("signature")

	pairs := make([]string, 0, len(params))
	for k, vals := range params {
		if len(vals) == 0 {
			continue
		}
		pairs = append(pairs, k+"="+vals[0])
	}
	sort.Strings(pairs)
	checkString := strings.Join(pairs, "\n")

	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(botToken))
	secretKey := secret.Sum(nil)

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(checkString))
	calc := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(strings.ToLower(calc)), []byte(strings.ToLower(receivedHash))) {
		return nil, errors.New("invalid hash signature")
	}

	userRaw := strings.TrimSpace(params.Get("user"))
	if userRaw == "" {
		return map[string]any{}, nil
	}
	userRaw = strings.ReplaceAll(userRaw, `\/`, `/`)
	var user map[string]any
	if err := json.Unmarshal([]byte(userRaw), &user); err != nil {
		return nil, err
	}
	return user, nil
}
