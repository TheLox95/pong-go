package main

import "math/rand/v2"

type Vector2 struct {
	x, y int32
}

func randAxis() float32 {
	if rand.IntN(2) == 0 {
		return -1
	}
	return 1
}

