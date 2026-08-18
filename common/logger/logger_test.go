package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestLogger(t *testing.T, output *bytes.Buffer, level slog.Leveler) *slog.Logger {
	t.Helper()
	log, err := New(Config{Level: level, Output: output})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if log == nil {
		t.Fatal("New() returned a nil logger")
	}
	return log
}

func decodeJSONRecords(t *testing.T, data []byte) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	var records []map[string]any
	for decoder.More() {
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			t.Fatalf("Decode(%q) error = %v", data, err)
		}
		records = append(records, record)
	}
	return records
}

func TestConfigDefaults(t *testing.T) {
	resolved := (Config{}).withDefaults()
	if resolved.Output != os.Stdout {
		t.Errorf("default Output = %v, want os.Stdout", resolved.Output)
	}
	if resolved.Level != slog.LevelInfo {
		t.Errorf("default Level = %v, want %v", resolved.Level, slog.LevelInfo)
	}
}

func TestNewCreatesJSONLoggerWithTimestampAndSource(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil)
	log.Info("structured message", "component", "payments")

	records := decodeJSONRecords(t, output.Bytes())
	if len(records) != 1 {
		t.Fatalf("record count = %d, want 1; output = %q", len(records), output.String())
	}
	record := records[0]
	if record[slog.MessageKey] != "structured message" || record["component"] != "payments" {
		t.Errorf("record = %#v, want structured message and component", record)
	}

	timestamp, ok := record[slog.TimeKey].(string)
	if !ok {
		t.Fatalf("time = %#v, want an RFC3339 string", record[slog.TimeKey])
	}
	parsed, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		t.Fatalf("time.Parse(RFC3339, %q) error = %v", timestamp, err)
	}
	if !strings.HasSuffix(timestamp, "Z") || parsed.Location() != time.UTC {
		t.Errorf("time = %q, want UTC RFC3339 with Z suffix", timestamp)
	}

	source, ok := record[slog.SourceKey].(map[string]any)
	if !ok {
		t.Fatalf("source = %#v, want a JSON object", record[slog.SourceKey])
	}
	file, ok := source["file"].(string)
	if !ok || filepath.Base(file) != "logger_test.go" {
		t.Errorf("source.file = %#v, want logger_test.go", source["file"])
	}
}

func TestNewAlwaysUsesJSON(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil)
	log.Info("message one")
	log.Warn("message two")

	records := decodeJSONRecords(t, output.Bytes())
	if len(records) != 2 {
		t.Fatalf("decoded JSON record count = %d, want 2; output = %q", len(records), output.String())
	}
	for index, record := range records {
		if _, ok := record[slog.TimeKey]; !ok {
			t.Errorf("record %d has no time: %#v", index, record)
		}
		if _, ok := record[slog.SourceKey]; !ok {
			t.Errorf("record %d has no source: %#v", index, record)
		}
	}
}

func TestNewRespectsConfiguredLevel(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, slog.LevelWarn)
	log.Debug("filtered debug")
	log.Info("filtered info")
	log.Warn("visible warn")

	records := decodeJSONRecords(t, output.Bytes())
	if len(records) != 1 || records[0][slog.MessageKey] != "visible warn" {
		t.Fatalf("records = %#v, want only visible warn", records)
	}
	if strings.Contains(output.String(), "filtered") {
		t.Errorf("lower-level record was not filtered: %s", output.String())
	}
}

func TestNewDoesNotChangeDefault(t *testing.T) {
	original := slog.Default()
	var output bytes.Buffer
	_ = newTestLogger(t, &output, nil)
	if Default() != original {
		t.Fatal("New() changed the default logger")
	}
}

func TestSetDefaultSynchronizesDefaults(t *testing.T) {
	original := slog.Default()
	t.Cleanup(func() { SetDefault(original) })

	want := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	SetDefault(want)
	if Default() != want || slog.Default() != want {
		t.Error("SetDefault() did not synchronize package and slog defaults")
	}
}

func TestPackageContextFunctionsEmitJSONAtExpectedLevels(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, slog.LevelDebug)
	original := Default()
	SetDefault(log)
	t.Cleanup(func() { SetDefault(original) })

	DebugContext(nil, "debug message")
	InfoContext(context.Background(), "info message")
	WarnContext(context.Background(), "warn message")
	ErrorContext(context.Background(), "error message")

	records := decodeJSONRecords(t, output.Bytes())
	if len(records) != 4 {
		t.Fatalf("record count = %d, want 4; output = %q", len(records), output.String())
	}
	wantLevels := []string{"DEBUG", "INFO", "WARN", "ERROR"}
	for index, want := range wantLevels {
		if got := records[index][slog.LevelKey]; got != want {
			t.Errorf("record %d level = %v, want %s", index, got, want)
		}
		source := records[index][slog.SourceKey].(map[string]any)
		if got := filepath.Base(source["file"].(string)); got != "logger_test.go" {
			t.Errorf("record %d source = %q, want logger_test.go", index, got)
		}
	}
}

func TestSensitiveAttributesAreRedactedCaseInsensitively(t *testing.T) {
	var output bytes.Buffer
	log := newTestLogger(t, &output, nil)
	log.Info("message",
		"password", "secret",
		"ToKeN", 123,
		"AUTHORIZATION", true,
		"Card_Number", "4111111111111111",
		"CvV", 999,
		"token_count", 7,
		slog.Group("payment",
			slog.String("merchant", "shop-1"),
			slog.String("card_number", "5555555555554444"),
			slog.Int("CVV", 123),
		),
	)

	record := decodeJSONRecords(t, output.Bytes())[0]
	for _, key := range []string{"password", "ToKeN", "AUTHORIZATION", "Card_Number", "CvV"} {
		if got := record[key]; got != redactedValue {
			t.Errorf("%s = %#v, want %q", key, got, redactedValue)
		}
	}
	if got := record["token_count"]; got != float64(7) {
		t.Errorf("token_count = %#v, want numeric 7", got)
	}
	payment := record["payment"].(map[string]any)
	if payment["merchant"] != "shop-1" || payment["card_number"] != redactedValue || payment["CVV"] != redactedValue {
		t.Errorf("payment group was not selectively redacted: %#v", payment)
	}
	if strings.Contains(output.String(), "secret") || strings.Contains(output.String(), "4111111111111111") {
		t.Errorf("output contains an unredacted value: %s", output.String())
	}
}
