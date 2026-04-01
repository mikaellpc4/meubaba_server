package replayManager

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ReplayClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewReplayClient(baseURL string) *ReplayClient {
	return &ReplayClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type RecordRequest struct {
	RtspURL   string    `json:"rtsp_url"`
	GameID    int       `json:"game_id"`
	CamID     int       `json:"cam_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

func (c *ReplayClient) ScheduleRecord(req []RecordRequest) error {
	endpoint := fmt.Sprintf("%s/record", c.BaseURL)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal recording request: %w", err)
	}

	res, err := c.HTTPClient.Post(endpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send request to replay manager: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("replay manager returned non-200 status: %d", res.StatusCode)
	}

	return nil
}
