package main

import (
	"bytes"
	//"fmt"
	"image/color"
	"log"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type KrestNul struct {
	arrModel  [3][3]int // 0 пусто, 1 крестик, -1 нолик
	drawKrest bool
	gameOver  bool
}

var krestNul *KrestNul
var once sync.Once
var mplusNormalFace *text.GoTextFace
var mplusFaceSource *text.GoTextFaceSource

func getKrestNul() *KrestNul {
	once.Do(func() {
		krestNul = new(KrestNul)
		//---
		s, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
		if err != nil {
			log.Fatal(err)
		}
		mplusFaceSource = s
		mplusNormalFace = &text.GoTextFace{
			Source: mplusFaceSource,
			Size:   80,
		}
	})
	return krestNul
}

type Game struct{}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	screen.Fill(color.Black)
	vector.StrokeLine(screen, 100, 100, 400, 100, 1, color.White, false)
	vector.StrokeLine(screen, 100, 200, 400, 200, 1, color.White, false)
	vector.StrokeLine(screen, 100, 300, 400, 300, 1, color.White, false)
	vector.StrokeLine(screen, 100, 400, 400, 400, 1, color.White, false)

	vector.StrokeLine(screen, 100, 100, 100, 400, 1, color.White, false)
	vector.StrokeLine(screen, 200, 100, 200, 400, 1, color.White, false)
	vector.StrokeLine(screen, 300, 100, 300, 400, 1, color.White, false)
	vector.StrokeLine(screen, 400, 100, 400, 400, 1, color.White, false)

	renderKrestNul := func() {
		var xR, yR int
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if getKrestNul().arrModel[j][i] != 0 {
					xR = 150 + i*100
					yR = 150 + j*100
					if getKrestNul().arrModel[j][i] == 1 {
						//рисуем крестик
						vector.StrokeLine(screen, float32(xR-35), float32(yR-35), float32(xR+35), float32(yR+35), 2, color.White, false)
						vector.StrokeLine(screen, float32(xR-35), float32(yR+35), float32(xR+35), float32(yR-35), 2, color.White, false)
					} else {
						//рисуем нолик
						vector.StrokeCircle(screen, float32(xR), float32(yR), 35, 2, color.White, false)
					}
				}
			}
		}
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		if !getKrestNul().gameOver {
			x, y := ebiten.CursorPosition()
			getCoordModel(x, y)
			//fmt.Println(getKrestNul().arrModel)
		}
		checkGameOver()
	}
	if getKrestNul().gameOver {
		op := &text.DrawOptions{}
		op.GeoM.Translate(30, 180)
		op.LineSpacing = mplusNormalFace.Size * 1.5
		op.ColorScale.ScaleWithColor(color.RGBA{255, 0, 0, 255})
		text.Draw(screen, "Game over!", mplusNormalFace, op)
	}

	renderKrestNul()
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 500, 500
}

func getCoordModel(x int, y int) {
	if x < 100 || x > 400 || y < 100 || y > 400 {
		return
	}
	var xM, yM int
	//находим  xM
	if x <= 200 {
		xM = 0
	}
	if x >= 300 {
		xM = 2
	}
	if x > 200 && x < 300 {
		xM = 1
	}
	//находим  yM
	if y <= 200 {
		yM = 0
	}
	if y >= 300 {
		yM = 2
	}
	if y > 200 && y < 300 {
		yM = 1
	}

	if getKrestNul().arrModel[yM][xM] == 0 {
		if getKrestNul().drawKrest {
			getKrestNul().arrModel[yM][xM] = 1
		} else {
			getKrestNul().arrModel[yM][xM] = -1
		}
		getKrestNul().drawKrest = !getKrestNul().drawKrest
	}
}

func checkGameOver() bool {
	//проверяем по горизонталям
	for i := 0; i < 3; i++ {
		sum := 0
		for j := 0; j < 3; j++ {
			sum = sum + getKrestNul().arrModel[i][j]
		}
		if sum == 3 || sum == -3 {
			getKrestNul().gameOver = true
			return true
		}
	}
	//проверяем по вертикалям
	for i := 0; i < 3; i++ {
		sum := 0
		for j := 0; j < 3; j++ {
			sum = sum + getKrestNul().arrModel[j][i]
		}
		if sum == 3 || sum == -3 {
			getKrestNul().gameOver = true
			return true
		}
	}
	//проверяем по диагоналям
	sum := getKrestNul().arrModel[0][0] + getKrestNul().arrModel[1][1] + getKrestNul().arrModel[2][2]
	//fmt.Println("sum = ", sum)
	if sum == 3 || sum == -3 {
		getKrestNul().gameOver = true
		return true
	}
	sum = getKrestNul().arrModel[0][2] + getKrestNul().arrModel[1][1] + getKrestNul().arrModel[2][0]
	if sum == 3 || sum == -3 {
		getKrestNul().gameOver = true
		return true
	}

	return false
}

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.RunGame(&Game{})
}
