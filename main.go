package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"

	"github.com/thelox95/ponggo/assets"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

type GameMode int

const (
	ModeTitle GameMode = iota
	ModePlay
)

const (
	WindowHeight = 480
	WindowWidth  = 640

	BallRadius = 12

	PlayerWidth  = 10
	PlayerHeight = 100

	GameDificulty    = 5
	BotDelay         = 2
	BaseScorePadding = 30
)

var BallSpeed int32 = 2
var BotSpeed int32 = 1

var mplusFaceSource *text.GoTextFaceSource

type Game struct {
	player Player
	bot    Player
	ball   Ball
	score  struct{ player, bot int }
	mode   GameMode

	audioPlayer *audio.Player
}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyQ) {
		return ebiten.Termination
	}
	if ebiten.IsKeyPressed(ebiten.KeyEnter) {
		g.mode = ModePlay
	}

	if g.mode != ModePlay {
		return nil
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		g.player.pos.y += 3
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		g.player.pos.y -= 3
	}
	g.ball.pos.x += (BallSpeed * g.ball.dir)
	g.ball.pos.y += (1 * g.ball.axis)

	ballBotDiff := (g.ball.pos.y - (g.bot.pos.y + PlayerHeight))
	if g.ball.pos.y < g.bot.pos.y && ballBotDiff < BotDelay {
		g.bot.pos.y -= 1 * BotSpeed
	} else if ballBotDiff > BotDelay && g.ball.pos.y > g.bot.pos.y {
		g.bot.pos.y += 1 * BotSpeed
	}

	if g.player.didHit(g.ball) || g.bot.didHit(g.ball) {
		g.ball.axis = int32(randAxis())
		g.ball.dir = g.ball.dir - (g.ball.dir * 2)
	}

	if g.player.didHit(g.ball) {
		g.audioPlayer.Rewind()
		g.audioPlayer.Play()
		g.score.player += 1
		if g.score.player%GameDificulty == 0 {
			BallSpeed += 1
		}
	}
	if g.bot.didHit(g.ball) {
		g.audioPlayer.Rewind()
		g.audioPlayer.Play()
		g.score.bot += 1
		if g.score.bot%GameDificulty == 0 {
			BallSpeed += 1
		}
		if g.score.bot%20 == 0 {
			BotSpeed += 1
		}

	}

	if g.ball.didHitBorders() {
		g.ball.axis = g.ball.axis - (g.ball.axis * 2)
	}

	if g.ball.didHitWindow() {
		g.ball.dir = g.ball.dir - (g.ball.dir * 2)
		g.ball.pos.x = WindowWidth/2 - BallRadius
		g.ball.pos.y = WindowHeight/2 - BallRadius
		if g.ball.dir < 0 {
			g.score.player += 1
		} else {
			g.score.bot += 1
		}
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &text.DrawOptions{}
	op.ColorScale.ScaleWithColor(color.White)

	if g.mode == ModeTitle {
		op.GeoM.Translate(WindowWidth/2-(WindowWidth/5), 20)
		text.Draw(screen, "Pong!", &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   88,
		}, op)

		op.GeoM.Reset()
		op.GeoM.Translate(WindowWidth/4, WindowHeight/2)
		text.Draw(screen, "[Enter] to play | [q] to exit", &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   25,
		}, op)

		op.GeoM.Reset()
		op.GeoM.Translate(WindowWidth/6, WindowHeight/2+(WindowHeight/3))
		text.Draw(screen, "By github.com/TheLox95", &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   38,
		}, op)
	}

	if g.mode == ModePlay {
		for i := 0; i < WindowHeight; i++ {
			if i%20 == 0 {
				vector.FillRect(screen, float32(WindowWidth/2), float32(i), 4, 8, color.RGBA{255, 255, 255, 1}, false)
			}
		}
		vector.FillRect(screen, float32(g.bot.pos.x), float32(g.bot.pos.y), PlayerWidth, PlayerHeight, color.RGBA{255, 255, 255, 1}, false)
		vector.FillCircle(screen, float32(g.ball.pos.x), float32(g.ball.pos.y), BallRadius, color.RGBA{255, 255, 255, 1}, false)
		vector.FillRect(screen, float32(g.player.pos.x), float32(g.player.pos.y), PlayerWidth, PlayerHeight, color.RGBA{255, 255, 255, 1}, false)
		vector.FillRect(screen, float32(g.bot.pos.x), float32(g.bot.pos.y), PlayerWidth, PlayerHeight, color.RGBA{255, 255, 255, 1}, false)

		digits := 0
		n := g.score.player
		for n > 0 {
			n = n / 10
			digits++
		}
		op.GeoM.Translate(float64((WindowWidth/2)-(BaseScorePadding+(digits*20))), 20)
		score := fmt.Sprintf("%d   %d", g.score.player, g.score.bot)
		text.Draw(screen, score, &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   44,
		}, op)

	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return WindowWidth, WindowHeight
}

func main() {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		log.Fatal(err)
	}

	beep, err := wav.DecodeWithSampleRate(48000, bytes.NewReader(sounds.BeepWAV))
	if err != nil {
		log.Fatal(err)
	}

	audioContext := audio.NewContext(48000)

	audioPlayer, err := audioContext.NewPlayer(beep)
	if err != nil {
		log.Fatal(err)
	}
	mplusFaceSource = s
	ebiten.SetWindowSize(WindowWidth, WindowHeight)
	ebiten.SetWindowTitle("Pong!")
	g := &Game{mode: ModeTitle, ball: Ball{dir: 1, axis: 1, pos: Vector2{x: WindowWidth / 2, y: WindowHeight / 2}}, player: Player{pos: Vector2{x: 15, y: WindowHeight/WindowHeight - 2}}, bot: Player{pos: Vector2{x: WindowWidth - PlayerWidth - 15, y: WindowHeight / 2}}, audioPlayer: audioPlayer}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
