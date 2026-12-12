package main

type Ball struct {
	pos  Vector2
	dir  int32
	axis int32
}

func (b Ball) didHitWindow() bool {
	return (b.pos.x-BallRadius) <= 0 || (b.pos.x+BallRadius) >= WindowWidth
}

func (b Ball) didHitBorders() bool {
	return (b.pos.y-BallRadius) <= 0 || (b.pos.y+BallRadius) >= WindowHeight
}
