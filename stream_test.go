package stream

import (
	"reflect"
	"strconv"
	"testing"
)

func assertEqual[T any](t *testing.T, name string, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

func TestToStream(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", []int{}, nil},
		{"single", []int{1}, []int{1}},
		{"multiple", []int{1, 2, 3}, []int{1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertEqual(t, tt.name, ToStream(tt.in).Collect(), tt.want)
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name      string
		in        []int
		predicate func(int) bool
		want      []int
	}{
		{"keep matching", []int{1, 2, 3, 4}, func(i int) bool { return i%2 == 0 }, []int{2, 4}},
		{"keep none", []int{1, 2, 3}, func(i int) bool { return i > 5 }, nil},
		{"keep all", []int{1, 2, 3}, func(i int) bool { return true }, []int{1, 2, 3}},
		{"empty input", []int{}, func(i int) bool { return true }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToStream(tt.in).Filter(tt.predicate).Collect()
			assertEqual(t, tt.name, got, tt.want)
		})
	}
}

func TestMap(t *testing.T) {
	tests := []struct {
		name      string
		in        []int
		transform func(int) string
		want      []string
	}{
		{"change type", []int{1, 2, 3}, strconv.Itoa, []string{"1", "2", "3"}},
		{"empty input", []int{}, strconv.Itoa, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToStream(tt.in).Map(tt.transform).Collect()
			assertEqual(t, tt.name, got, tt.want)
		})
	}
}

func TestChainedFilterMap(t *testing.T) {
	tests := []struct {
		name      string
		in        []int
		predicate func(int) bool
		transform func(int) string
		want      []string
	}{
		{
			"filter then map",
			[]int{1, 2, 3, 4},
			func(i int) bool { return i%2 == 0 },
			func(i int) string { return "even-" + strconv.Itoa(i) },
			[]string{"even-2", "even-4"},
		},
		{
			"filter nothing then map",
			[]int{1, 2},
			func(i int) bool { return false },
			func(i int) string { return strconv.Itoa(i) },
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToStream(tt.in).Filter(tt.predicate).Map(tt.transform).Collect()
			assertEqual(t, tt.name, got, tt.want)
		})
	}
}

func TestAllMatch(t *testing.T) {
	tests := []struct {
		name      string
		in        []int
		predicate func(int) bool
		want      bool
	}{
		{"all match", []int{1, 2, 3}, func(i int) bool { return i > 0 }, true},
		{"one fails", []int{1, -2, 3}, func(i int) bool { return i > 0 }, false},
		{"none match", []int{-1, -2}, func(i int) bool { return i > 0 }, false},
		{"empty input", []int{}, func(i int) bool { return false }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToStream(tt.in).AllMatch(tt.predicate)
			assertEqual(t, tt.name, got, tt.want)
		})
	}
}

func TestAnyMatch(t *testing.T) {
	tests := []struct {
		name      string
		in        []int
		predicate func(int) bool
		want      bool
	}{
		{"one matches", []int{1, 2, 3}, func(i int) bool { return i == 2 }, true},
		{"none match", []int{1, 2, 3}, func(i int) bool { return i > 5 }, false},
		{"first matches", []int{7, 2, 3}, func(i int) bool { return i == 7 }, true},
		{"empty input", []int{}, func(i int) bool { return true }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToStream(tt.in).AnyMatch(tt.predicate)
			assertEqual(t, tt.name, got, tt.want)
		})
	}
}
