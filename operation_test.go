package otter

import "testing"

// TODO(jack): Should be moved to document_test.go once shape is set.
//func TestApplyOperation(t *testing.T) {
//	content := []rune("hello world")
//	table := []struct {
//		op       Operation
//		expected string
//		err      error
//	}{
//		{
//			op:       Operation{Position: 0, Delete: 0, Insert: "not "},
//			expected: "not hello world",
//		},
//		{
//			op:       Operation{Position: 8, Delete: 2, Insert: ""},
//			expected: "hello wod",
//		},
//		{
//			op:       Operation{Position: 0, Delete: 11, Insert: "foobarbaz"},
//			expected: "foobarbaz",
//		},
//		{
//			op:       Operation{Position: 99, Delete: 0, Insert: " hi"},
//			expected: "hello world",
//			err:      ErrOutOfBounds,
//		},
//		{
//			op:       Operation{Position: 9, Delete: 10, Insert: ""},
//			expected: "hello world",
//			err:      ErrOutOfBounds,
//		},
//		{
//			op:       Operation{Position: 2, Delete: 20, Insert: "evil text"},
//			expected: "hello world",
//			err:      ErrOutOfBounds,
//		},
//		{
//			op:       Operation{Position: 20, Delete: 1, Insert: "evil text"},
//			expected: "hello world",
//			err:      ErrOutOfBounds,
//		},
//	}
//
//	for _, test := range table {
//		got, err := ApplyOperation(content, test.op)
//		if err != test.err {
//			t.Errorf("Unexpected error for Apply(). want=%v, got=%v", test.err, err)
//		}
//		if string(got) != test.expected {
//			t.Errorf("Unexpected result for Apply(). want=%q, got=%q", test.expected, string(got))
//		}
//	}
//}

func TestCompose(t *testing.T) {
	table := []struct {
		first, second Operation
		expected      Operation
		ok            bool
	}{
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "h"},
			second:   Operation{Position: 1, Delete: 0, Insert: "i"},
			expected: Operation{Position: 0, Delete: 0, Insert: "hi"},
			ok:       true,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "h"},
			second:   Operation{Position: 0, Delete: 0, Insert: "i"},
			expected: Operation{Position: 0, Delete: 0, Insert: "ih"},
			ok:       true,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "sup"},
			second:   Operation{Position: 3, Delete: 0, Insert: "er "},
			expected: Operation{Position: 0, Delete: 0, Insert: "super "},
			ok:       true,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "sup"},
			second:   Operation{Position: 4, Delete: 0, Insert: "er "},
			expected: Operation{},
			ok:       false,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "super"},
			second:   Operation{Position: 1, Delete: 1, Insert: "ou"},
			expected: Operation{Position: 0, Delete: 0, Insert: "souper"},
			ok:       true,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "hello world"},
			second:   Operation{Position: 6, Delete: 5, Insert: "merge"},
			expected: Operation{Position: 0, Delete: 0, Insert: "hello merge"},
			ok:       true,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "💩💩"},
			second:   Operation{Position: 0, Delete: 1, Insert: "🤢"},
			expected: Operation{Position: 0, Delete: 0, Insert: "🤢💩"},
			ok:       true,
		},
		{
			first:    Operation{Position: 0, Delete: 0, Insert: "💩💩💩💩"},
			second:   Operation{Position: 1, Delete: 1, Insert: "🤢"},
			expected: Operation{Position: 0, Delete: 0, Insert: "💩🤢💩💩"},
			ok:       true,
		},
		{
			second:   Operation{Position: 0, Delete: 10, Insert: "no first"},
			expected: Operation{Position: 0, Delete: 10, Insert: "no first"},
			ok:       true,
		},
	}

	for _, test := range table {
		got, ok := Compose(test.first, test.second)
		if ok != test.ok {
			t.Errorf("Unexpected ok for MergeOperations(). want=%v, got=%v", test.ok, ok)
		}
		if got != test.expected {
			t.Errorf("Unexpected result for MergeOperations(). want=%+v, got=%+v", test.expected, got)
		}
	}
}
