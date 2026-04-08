package vkmusic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	token     string
	userAgent string
	http      *http.Client
}

type Track struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Duration int    `json:"duration"`
	CoverURL string `json:"cover_url,omitempty"`
	URLAPI   string `json:"url_api,omitempty"`
}

type Song struct {
	TrackID string
	Title   string
	Artist  string
	URL     string
}

func NewClient(token, userAgent string) (*Client, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("vk token is empty")
	}
	userAgent = strings.TrimSpace(userAgent)
	if userAgent == "" {
		userAgent = "VKAndroidApp/8.120-13180 (Android 13; SDK 33; arm64-v8a; Google Pixel 6 Pro; ru; 320dpi)"
	}
	return &Client{
		token:     token,
		userAgent: userAgent,
		http:      &http.Client{Timeout: 20 * time.Second},
	}, nil
}

func (c *Client) SearchTracks(ctx context.Context, query string, limit int) ([]Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("empty query")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	vals := url.Values{}
	vals.Set("access_token", c.token)
	vals.Set("v", "5.131")
	vals.Set("q", query)
	vals.Set("count", strconv.Itoa(limit))
	vals.Set("sort", "2")
	vals.Set("auto_complete", "1")

	endpoint := "https://api.vk.com/method/audio.search?" + vals.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var payload struct {
		Error *struct {
			ErrorCode int    `json:"error_code"`
			Msg       string `json:"error_msg"`
		} `json:"error"`
		Response struct {
			Items []struct {
				ID       int    `json:"id"`
				OwnerID  int    `json:"owner_id"`
				Title    string `json:"title"`
				Artist   string `json:"artist"`
				Duration int    `json:"duration"`
				Album    *struct {
					Thumb *struct {
						Photo600 string `json:"photo_600"`
						Photo300 string `json:"photo_300"`
						Photo68  string `json:"photo_68"`
					} `json:"thumb"`
				} `json:"album"`
			} `json:"items"`
		} `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Error != nil {
		return nil, fmt.Errorf("vk api error %d: %s", payload.Error.ErrorCode, strings.TrimSpace(payload.Error.Msg))
	}

	out := make([]Track, 0, len(payload.Response.Items))
	for _, it := range payload.Response.Items {
		cover := ""
		if it.Album != nil && it.Album.Thumb != nil {
			cover = strings.TrimSpace(it.Album.Thumb.Photo600)
			if cover == "" {
				cover = strings.TrimSpace(it.Album.Thumb.Photo300)
			}
			if cover == "" {
				cover = strings.TrimSpace(it.Album.Thumb.Photo68)
			}
		}
		trackID := fmt.Sprintf("%d_%d", it.OwnerID, it.ID)
		out = append(out, Track{
			ID:       trackID,
			Title:    strings.TrimSpace(it.Title),
			Artist:   strings.TrimSpace(it.Artist),
			Duration: it.Duration,
			CoverURL: cover,
			URLAPI:   "/api/music/download/" + trackID,
		})
	}
	return out, nil
}

func (c *Client) GetAudioURL(ctx context.Context, trackID string) (*Song, error) {
	trackID = strings.TrimSpace(trackID)
	if trackID == "" {
		return nil, errors.New("empty track id")
	}
	vals := url.Values{}
	vals.Set("access_token", c.token)
	vals.Set("v", "5.131")
	vals.Set("audios", trackID)

	endpoint := "https://api.vk.com/method/audio.getById?" + vals.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var payload struct {
		Error *struct {
			ErrorCode int    `json:"error_code"`
			Msg       string `json:"error_msg"`
		} `json:"error"`
		Response []struct {
			ID      int    `json:"id"`
			OwnerID int    `json:"owner_id"`
			Title   string `json:"title"`
			Artist  string `json:"artist"`
			URL     string `json:"url"`
		} `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Error != nil {
		return nil, fmt.Errorf("vk api error %d: %s", payload.Error.ErrorCode, strings.TrimSpace(payload.Error.Msg))
	}
	if len(payload.Response) == 0 {
		return nil, nil
	}
	it := payload.Response[0]
	return &Song{
		TrackID: fmt.Sprintf("%d_%d", it.OwnerID, it.ID),
		Title:   strings.TrimSpace(it.Title),
		Artist:  strings.TrimSpace(it.Artist),
		URL:     strings.TrimSpace(it.URL),
	}, nil
}

func (c *Client) Recommendations(ctx context.Context, trackID, query string, limit int) ([]Track, error) {
	if strings.TrimSpace(query) != "" {
		return c.SearchTracks(ctx, query, limit)
	}
	if strings.TrimSpace(trackID) != "" {
		song, err := c.GetAudioURL(ctx, trackID)
		if err != nil {
			return nil, err
		}
		if song == nil || song.Artist == "" {
			return nil, nil
		}
		items, err := c.SearchTracks(ctx, song.Artist, limit)
		if err != nil {
			return nil, err
		}
		out := make([]Track, 0, len(items))
		for _, it := range items {
			if it.ID == trackID {
				continue
			}
			out = append(out, it)
		}
		return out, nil
	}
	return c.SearchTracks(ctx, "Top 100", limit)
}
