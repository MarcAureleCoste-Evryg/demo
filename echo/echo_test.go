package echo

import "testing"

func TestEcho(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "standard greeting",
			input: "Hello, World!",
			want:  "Hello, World!",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "special characters",
			input: "!@#$%^&*()_+",
			want:  "!@#$%^&*()_+",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Echo(tt.input)
			if got != tt.want {
				t.Errorf("Echo(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
