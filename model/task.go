// Package model описує повідомлення, що передаються через чергу.
package model

import (
	"crypto/rand"
	"fmt"
	"time"
)

// VideoTask — завдання на підготовку медіапотоку.
type VideoTask struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
}

var supported = map[string]bool{
	"360p": true, "480p": true, "720p": true,
	"1080p": true, "1440p": true, "2160p": true,
}

// NewVideoTask створює завдання з новим UUID v4.
func NewVideoTask(filename, resolution string) VideoTask {
	return VideoTask{
		ID:         newUUID(),
		Filename:   filename,
		Resolution: resolution,
		CreatedAt:  time.Now().UTC(),
	}
}

// Validate перевіряє коректність полів завдання.
func (t VideoTask) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("empty task id")
	}
	if t.Filename == "" {
		return fmt.Errorf("empty filename")
	}
	if !supported[t.Resolution] {
		return fmt.Errorf("unsupported resolution %q", t.Resolution)
	}
	return nil
}

func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
