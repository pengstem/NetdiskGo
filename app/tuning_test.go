package app

import (
	"encoding/json"
	"testing"
	"time"
)

func TestInterruptedAutoTuneAcrossRestarts(t *testing.T) {
	now := time.Now()
	var s settings
	if !s.beginAutoTune(2, now) {
		t.Fatal("first probe skipped")
	}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var restarted settings
	if err := json.Unmarshal(data, &restarted); err != nil {
		t.Fatal(err)
	}
	if !restarted.beginAutoTune(0, now) {
		t.Fatal("other membership blocked")
	}
	if restarted.beginAutoTune(2, now.Add(tuneMaxAge-time.Second)) {
		t.Fatal("retried interrupted probe too soon")
	}
	if !restarted.beginAutoTune(2, now.Add(tuneMaxAge)) {
		t.Fatal("weekly retry skipped")
	}
}
