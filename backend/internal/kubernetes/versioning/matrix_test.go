package versioning

import "testing"

func TestAssess(t *testing.T) {
	t.Run("supported version", func(t *testing.T) {
		result := Assess("v1.34.2")
		if !result.Supported {
			t.Fatalf("expected supported version, got %#v", result)
		}
		if result.Minor != 34 {
			t.Fatalf("expected minor 34, got %d", result.Minor)
		}
	})

	t.Run("unsupported old version", func(t *testing.T) {
		result := Assess("v1.27.9")
		if result.Supported || !result.TooOld {
			t.Fatalf("expected too-old version, got %#v", result)
		}
	})

	t.Run("unsupported future version", func(t *testing.T) {
		result := Assess("v1.37.0")
		if result.Supported || !result.TooNew {
			t.Fatalf("expected too-new version, got %#v", result)
		}
	})
}
