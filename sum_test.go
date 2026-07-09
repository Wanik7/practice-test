package main

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name   string
		input  []any
		output any
	}{{
		name:   "Valid input 0 and 0",
		input:  []any{0, 0},
		output: 0,
	},
		{
			name:   "Valid input 3 and 5",
			input:  []any{3, 5},
			output: 8,
		},
		{
			name:   "Valid input 10 and -5",
			input:  []any{10, -5},
			output: 5,
		},
		{
			name:   "Valid input 14, 8, 87",
			input:  []any{14, 8, 87},
			output: 109,
		},
		{
			name:   "Valid input 1, 2, 3, 4, 5, 6, 7, 8, 9, 10",
			input:  []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			output: 55,
		},
		{
			name:   "Valid input 1",
			input:  []any{1},
			output: 1,
		},
		{
			name:   "Valid input 'Hello' and ' World'",
			input:  []any{"Hello", " World"},
			output: "Hello World",
		},
		{
			name:   "Valid input 'Hello', ' World', and '!",
			input:  []any{"Hello", " World", "!"},
			output: "Hello World!",
		},
		{
			name:   "Valid input ''",
			input:  []any{""},
			output: "",
		},
		{
			name:   "Valid input 2.5 and 6.5",
			input:  []any{2.5, 6.5},
			output: 9.0,
		},
		{
			name:   "Valid input 2.5, 6.5, and 8.8",
			input:  []any{2.5, 6.5, 8.8},
			output: 17.8,
		},
		{
			name:   "Valid input 2.5, 6.5, 8.8, and 10.1",
			input:  []any{2.5, 6.5, 8.8, 10.1},
			output: 27.9,
		},
		{
			name:   "Invalid input 1 and 2.5",
			input:  []any{1, 2.5},
			output: "there was an error trying to add [2.5] to a [int]",
		},
		{
			name:   "Invalid input 1 and 'Hello'",
			input:  []any{1, "Hello"},
			output: "there was an error trying to add [Hello] to a [int]",
		},
		{
			name:   "Invalid input 'Hello' and 1",
			input:  []any{"Hello", 1},
			output: "there was an error trying to add [1] to a [string]",
		},
		{
			name:   "Invalid input 2.5 and 1",
			input:  []any{2.5, 1},
			output: "there was an error trying to add [1] to a [float64]",
		},
		{
			name:   "Invalid input 3 and 'Hello'",
			input:  []any{3, "Hello"},
			output: "there was an error trying to add [Hello] to a [int]",
		},
		{
			name:   "Invalid input []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}",
			input:  []any{[]any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
			output: "this type is not supported: [[1 2 3 4 5 6 7 8 9 10]]",
		},
		{
			name: "Invalid input struct{name: 'John', age: 30}",
			input: []any{struct {
				name string
				age  int
			}{name: "John", age: 30}},
			output: "this type is not supported: [{John 30}]",
		},
		{
			name: "Invalid input 1 and struct{name: 'John', age: 30}",
			input: []any{1, struct {
				name string
				age  int
			}{name: "John", age: 30}},
			output: "this type is not supported: [{John 30}]",
		},
		{
			name:   "Invalid input nil",
			input:  []any{nil},
			output: "this type is not supported: [<nil>]",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Sum(test.input...)
			if err, ok := result.(error); ok {
				if err.Error() != test.output {
					t.Errorf("Sum(%v) = %v; want %v", test.input, err.Error(), test.output)
				}
			} else {
				if result != test.output {
					t.Errorf("Sum(%v) = %v; want %v", test.input, result, test.output)
				}
			}
		})
	}
}

func BenchmarkSum(b *testing.B) {
	b.Run("Ints", func(b *testing.B) {
		inputs := []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		b.ResetTimer()
		for b.Loop() {
			_ = Sum(inputs...)
		}
	})

	b.Run("Floats", func(b *testing.B) {
		inputs := []any{2.5, 6.5, 8.8, 10.1, 12.3, 14.5, 16.7}
		b.ResetTimer()
		for b.Loop() {
			_ = Sum(inputs...)
		}
	})

	b.Run("Strings", func(b *testing.B) {
		inputs := []any{"a", "b", "c", "d", "e", "f", "g", "h"}
		b.ResetTimer()
		for b.Loop() {
			_ = Sum(inputs...)
		}
	})

	b.Run("True Ints", func(b *testing.B) {
		input := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		for b.Loop() {
			var result int
			for _, i := range input {
				result += i
			}
		}
	})
}
