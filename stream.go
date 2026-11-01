package stream

import (
	"iter"
	"slices"
)

type Stream[T any] struct {
	seq iter.Seq[T]
}

func (s Stream[T]) Seq() iter.Seq[T] { return s.seq }
func (s Stream[T]) Collect() []T     { return slices.Collect(s.seq) }

func ToStream[T any](vec []T) Stream[T] {
	return Stream[T]{
		seq: func(yield func(T) bool) {
			for _, e := range vec {
				if !yield(e) {
					return
				}
			}
		},
	}
}

func (s Stream[T]) Filter(predicate func(T) bool) Stream[T] {
	return Stream[T]{
		seq: func(yield func(T) bool) {
			for val := range s.seq {
				if predicate(val) && !yield(val) {
					return
				}
			}
		},
	}
}

func (s Stream[T]) Map[U any](transform func(T) U) Stream[U] {
	return Stream[U]{
		seq: func(yield func(U) bool) {
			for val := range s.seq {
				if !yield(transform(val)) {
					return
				}
			}
		},
	}
}

func (s Stream[T]) AllMatch(predicate func(T) bool) bool {
	for val := range s.seq {
		if !predicate(val) {
			return false
		}
	}
	return true
}

func (s Stream[T]) AnyMatch(predicate func(T) bool) bool {
	for val := range s.seq {
		if predicate(val) {
			return true
		}
	}
	return false
}
