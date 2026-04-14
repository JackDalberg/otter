package operation

import "testing"

func TestApply(t *testing.T) {
	content := []rune("hello world")
	table := []struct {
		op       Transform
		expected string
		err      error
	}{
		{
			op:       Transform{Position: 0, Delete: 0, Insert: "not "},
			expected: "not hello world",
		},
		{
			op:       Transform{Position: 8, Delete: 2, Insert: ""},
			expected: "hello wod",
		},
		{
			op:       Transform{Position: 0, Delete: 11, Insert: "foobarbaz"},
			expected: "foobarbaz",
		},
		{
			op:       Transform{Position: 99, Delete: 0, Insert: " hi"},
			expected: "hello world",
			err:      ErrOutOfBounds,
		},
		{
			op:       Transform{Position: 9, Delete: 10, Insert: ""},
			expected: "hello world",
			err:      ErrOutOfBounds,
		},
		{
			op:       Transform{Position: 2, Delete: 20, Insert: "evil text"},
			expected: "hello world",
			err:      ErrOutOfBounds,
		},
		{
			op:       Transform{Position: 20, Delete: 1, Insert: "evil text"},
			expected: "hello world",
			err:      ErrOutOfBounds,
		},
	}

	for _, test := range table {
		got, err := ApplyTransform(content, test.op)
		if err != test.err {
			t.Errorf("Unexpected error for Apply(). want=%v, got=%v", test.err, err)
		}
		if string(got) != test.expected {
			t.Errorf("Unexpected result for Apply(). want=%q, got=%q", test.expected, string(got))
		}
	}
}

func TestMergeTransforms(t *testing.T) {
	table := []struct {
		first, second Transform
		expected      Transform
		ok            bool
	}{
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "h"},
			second:   Transform{Position: 1, Delete: 0, Insert: "i"},
			expected: Transform{Position: 0, Delete: 0, Insert: "hi"},
			ok:       true,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "h"},
			second:   Transform{Position: 0, Delete: 0, Insert: "i"},
			expected: Transform{Position: 0, Delete: 0, Insert: "ih"},
			ok:       true,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "sup"},
			second:   Transform{Position: 3, Delete: 0, Insert: "er "},
			expected: Transform{Position: 0, Delete: 0, Insert: "super "},
			ok:       true,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "sup"},
			second:   Transform{Position: 4, Delete: 0, Insert: "er "},
			expected: Transform{},
			ok:       false,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "super"},
			second:   Transform{Position: 1, Delete: 1, Insert: "ou"},
			expected: Transform{Position: 0, Delete: 0, Insert: "souper"},
			ok:       true,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "hello world"},
			second:   Transform{Position: 6, Delete: 5, Insert: "merge"},
			expected: Transform{Position: 0, Delete: 0, Insert: "hello merge"},
			ok:       true,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "💩💩"},
			second:   Transform{Position: 0, Delete: 1, Insert: "🤢"},
			expected: Transform{Position: 0, Delete: 0, Insert: "🤢💩"},
			ok:       true,
		},
		{
			first:    Transform{Position: 0, Delete: 0, Insert: "💩💩💩💩"},
			second:   Transform{Position: 1, Delete: 1, Insert: "🤢"},
			expected: Transform{Position: 0, Delete: 0, Insert: "💩🤢💩💩"},
			ok:       true,
		},
		{
			second:   Transform{Position: 0, Delete: 10, Insert: "no first"},
			expected: Transform{Position: 0, Delete: 10, Insert: "no first"},
			ok:       true,
		},
	}

	for _, test := range table {
		got, ok := MergeTransforms(test.first, test.second)
		if ok != test.ok {
			t.Errorf("Unexpected ok for MergeTransforms(). want=%v, got=%v", test.ok, ok)
		}
		if got != test.expected {
			t.Errorf("Unexpected result for MergeTransforms(). want=%+v, got=%+v", test.expected, got)
		}
	}
}

//
//func TestFixEarly(t *testing.T) {
//	content := "hello world"
//	table := []struct {
//		op       Transform
//		expected string
//	}{
//		{
//			op:       {Position: 0, Delete: 0, Insert: "not ", Version: 1},
//			expected: "not hello world",
//		},
//		{
//			op:       {Position: 9, Delete: 6, Insert: "", Version: 2},
//			expected: "not hello",
//		},
//		{
//			op:       {Position: 10, Delete: 0, Insert: "hi", Version: 2},
//			expected: "not hello hi",
//		},
//	}
//
//}
//
//func TestFixLate(t *testing.T) {
//
//}
