package urlguard

import "testing"

func TestValidateAcceptsPublicHTTPURLs(t *testing.T) {
	tests := []string{
		"https://www.youtube.com/watch?v=abc123",
		"https://www.tiktok.com/@user/video/123",
		"http://example.com/video.mp4",
	}

	for _, raw := range tests {
		t.Run(raw, func(t *testing.T) {
			if err := Validate(raw); err != nil {
				t.Fatalf("Validate(%q) error = %v", raw, err)
			}
		})
	}
}

func TestValidateRejectsUnsafeURLs(t *testing.T) {
	tests := []string{
		"",
		"not a url",
		"ftp://example.com/file",
		"https://localhost/video",
		"https://127.0.0.1/video",
		"https://[::1]/video",
		"https://10.0.0.2/video",
		"https://172.16.0.1/video",
		"https://192.168.1.1/video",
		"https://169.254.1.1/video",
	}

	for _, raw := range tests {
		t.Run(raw, func(t *testing.T) {
			if err := Validate(raw); err == nil {
				t.Fatalf("Validate(%q) error = nil, want error", raw)
			}
		})
	}
}
