package notifier

import (
	"strings"
	"testing"
)

func TestFormatAnnouncement(t *testing.T) {
	title := "Test <Title> & something"
	url := "http://example.com"
	date := "01/01/2026 10:00"
	summary := "This is a <summary> & test"

	msg := FormatAnnouncement(title, url, date, summary)

	if !strings.Contains(msg, "Test &lt;Title&gt; &amp; something") {
		t.Errorf("Title was not escaped properly. Msg: %s", msg)
	}
	if !strings.Contains(msg, "This is a &lt;summary&gt; &amp; test") {
		t.Errorf("Summary was not escaped properly. Msg: %s", msg)
	}
}

func TestFormatEmail(t *testing.T) {
	from := "Sender <sender@example.com>"
	subject := "Hello & <Welcome>"
	date := "01/01/2026 10:00"
	body := "Body content <script>"

	msg := FormatEmail(from, subject, date, body, "test-msg-id")

	if !strings.Contains(msg, "Sender &lt;sender@example.com&gt;") {
		t.Errorf("From was not escaped properly. Msg: %s", msg)
	}
	if !strings.Contains(msg, "Hello &amp; &lt;Welcome&gt;") {
		t.Errorf("Subject was not escaped properly. Msg: %s", msg)
	}
	if !strings.Contains(msg, "Body content &lt;script&gt;") {
		t.Errorf("Body was not escaped properly. Msg: %s", msg)
	}
	if !strings.Contains(msg, "rfc822msgid%3Atest-msg-id") {
		t.Errorf("MessageID link was not generated properly. Msg: %s", msg)
	}
}
