package calc

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Errorf("Add(2, 3) = %d; want %d", got, want)
	}
}

func TestSub(t *testing.T) {
	got := Sub(5, 3)
	want := 2
	if got != want {
		t.Errorf("Sub(5, 3) = %d; want %d", got, want)
	}
}

func TestMult(t *testing.T) {
	got := Mult(2, 3)
	want := 6
	if got != want {
		t.Errorf("Mult(2, 3) = %d; want %d", got, want)
	}
}

func TestDiv(t *testing.T) {
	t.Run("valid division", func(t *testing.T) {
		got, err := Div(6, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := 2
		if got != want {
			t.Errorf("Div(6, 3) = %d; want %d", got, want)
		}
	})

	t.Run("division by zero", func(t *testing.T) {
		_, err := Div(6, 0)
		if err == nil {
			t.Error("expected error on division by zero, got nil")
		}
	})
}
