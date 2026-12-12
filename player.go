package main

type Player struct {
	pos Vector2
}

func (p Player) didHit(b Ball) bool {
	isBallInFront := ( b.pos.x - BallRadius ) < p.pos.x+PlayerWidth
	isBallBehind := b.pos.x+BallRadius > p.pos.x
	isBallAbove := b.pos.y+BallRadius > p.pos.y
	isBallBelow := b.pos.y < p.pos.y+PlayerHeight
	
	return isBallInFront && isBallBehind && isBallBelow && isBallAbove
}
