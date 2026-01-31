package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size 0", func(t *testing.T) {
		got := generateRandomElements(0)
		if len(got) != 0 {
			t.Fatalf("expected len 0, got %d", len(got))
		}
	})

	t.Run("negative size", func(t *testing.T) {
		got := generateRandomElements(-10)
		if len(got) != 0 {
			t.Fatalf("expected len 0, got %d", len(got))
		}
	})

	t.Run("size 5", func(t *testing.T) {
		got := generateRandomElements(5)
		if len(got) != 5 {
			t.Fatalf("expected len 5, got %d", len(got))
		}
		for i, v := range got {
			if v <= 0 {
				t.Fatalf("expected positive number at index %d, got %d", i, v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := maximum(nil); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
		if got := maximum([]int{}); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})

	t.Run("one element", func(t *testing.T) {
		if got := maximum([]int{7}); got != 7 {
			t.Fatalf("expected 7, got %d", got)
		}
	})

	t.Run("many elements", func(t *testing.T) {
		if got := maximum([]int{2, 9, 1, 9, 3}); got != 9 {
			t.Fatalf("expected 9, got %d", got)
		}
	})

	t.Run("already max first", func(t *testing.T) {
		if got := maximum([]int{10, 3, 2, 1}); got != 10 {
			t.Fatalf("expected 10, got %d", got)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := maxChunks(nil); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})

	t.Run("one element", func(t *testing.T) {
		if got := maxChunks([]int{42}); got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})

	t.Run("many elements equals maximum()", func(t *testing.T) {
		data := []int{5, 1, 9, 3, 7, 2, 8, 4, 6}
		want := maximum(data)
		got := maxChunks(data)
		if got != want {
			t.Fatalf("expected %d, got %d", want, got)
		}
	})

	t.Run("len меньше чанков", func(t *testing.T) {
		data := []int{1, 2, 3}
		want := 3
		got := maxChunks(data)
		if got != want {
			t.Fatalf("expected %d, got %d", want, got)
		}
	})
}
