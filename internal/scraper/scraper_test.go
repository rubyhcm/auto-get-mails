package scraper

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchPage(t *testing.T) {
	mockHTML := `
	<html>
	<body>
		<article class="node-baiviet" id="node-12345">
			<h2><a href="/thong-bao-1">Thông báo kiểm tra</a></h2>
			<div class="submitted">
				<span content="2026-05-22T10:00:00Z"></span>
			</div>
			<div class="field-name-body">
				<div class="field-item">Nội dung tóm tắt kiểm tra.</div>
			</div>
		</article>
	</body>
	</html>
	`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(mockHTML))
	}))
	defer server.Close()

	announcements, err := fetchPage(server.URL)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(announcements) != 1 {
		t.Fatalf("Expected 1 announcement, got %d", len(announcements))
	}

	a := announcements[0]
	if a.ID != 12345 {
		t.Errorf("Expected ID 12345, got %d", a.ID)
	}
	if a.Title != "Thông báo kiểm tra" {
		t.Errorf("Expected Title 'Thông báo kiểm tra', got '%s'", a.Title)
	}
	if a.URL != "https://sdh.uit.edu.vn/thong-bao-1" {
		t.Errorf("Expected URL 'https://sdh.uit.edu.vn/thong-bao-1', got '%s'", a.URL)
	}
	if a.Summary != "Nội dung tóm tắt kiểm tra." {
		t.Errorf("Expected Summary 'Nội dung tóm tắt kiểm tra.', got '%s'", a.Summary)
	}
	expectedDate, _ := time.Parse(time.RFC3339, "2026-05-22T10:00:00Z")
	if !a.Date.Equal(expectedDate) {
		t.Errorf("Expected Date %v, got %v", expectedDate, a.Date)
	}
}
