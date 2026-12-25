package localupload

import (
	"context"
	"testing"
)

func TestLocalTargets(t *testing.T) {
	s := NewLocalStorage("http://localhost:8080/", "uploads")
	put, get, err := s.GeneratePresignedUrl(context.Background(), "student/test image")
	if err != nil || put != "http://localhost:8080/api/local-upload/student/test%20image" || get != "http://localhost:8080/uploads/student/test%20image" {
		t.Fatalf("unexpected targets %q %q: %v", put, get, err)
	}
	for _, key := range []string{"", "..", "/"} {
		if _, _, err := s.GeneratePresignedUrl(context.Background(), key); err == nil {
			t.Errorf("accepted invalid key %q", key)
		}
	}
}
