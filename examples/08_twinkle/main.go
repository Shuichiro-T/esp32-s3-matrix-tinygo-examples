// 08_twinkle: ランダムな位置に、ランダムな色の光がふわっと灯っては消えるアニメーションです。
// 輝度は低めにしてあります。
package main

import (
	"image/color"
	"math/rand"
	"time"

	"esp32-s3-matrix-tinygo-examples/board"
	"esp32-s3-matrix-tinygo-examples/matrix"
)

const (
	brightness = 8                     // 全体の輝度（0〜board.MaxBrightness）
	frame      = 30 * time.Millisecond // 1 フレームの長さ
	spawnRate  = 35                    // 1 フレームで新しい光が灯る確率（%）
	riseStep   = 24                    // 明るくなる速さ（1 フレームあたり）
	fallStep   = 6                     // 暗くなる速さ（1 フレームあたり）
)

// sparkle は 1 ピクセル分の光の状態です。
type sparkle struct {
	level  uint8 // 現在の明るさ 0〜255
	rising bool  // 明るくなっている途中か
	hue    uint8 // 色相（matrix.Wheel に渡す）
}

func main() {
	m, err := matrix.New()
	if err != nil {
		for {
			println("matrix init failed:", err.Error())
			time.Sleep(time.Second)
		}
	}
	m.SetBrightness(brightness)

	var px [board.Height][board.Width]sparkle

	for {
		// 消えているピクセルを 1 つ選んで光らせる
		if rand.Intn(100) < spawnRate {
			x, y := rand.Intn(board.Width), rand.Intn(board.Height)
			if p := &px[y][x]; p.level == 0 {
				p.rising = true
				p.hue = uint8(rand.Intn(256))
			}
		}

		for y := range px {
			for x := range px[y] {
				p := &px[y][x]
				if p.rising {
					if p.level > 255-riseStep {
						p.level = 255
						p.rising = false
					} else {
						p.level += riseStep
					}
				} else if p.level > fallStep {
					p.level -= fallStep
				} else {
					p.level = 0
				}
				m.SetPixel(int16(x), int16(y), scale(matrix.Wheel(p.hue), p.level))
			}
		}
		m.Display()
		time.Sleep(frame)
	}
}

// scale は色 c を明るさ level（0〜255）倍にします。
// 消え際が自然に見えるよう、明るさは 2 乗してから掛けます。
func scale(c color.RGBA, level uint8) color.RGBA {
	l := uint32(level) * uint32(level) / 255
	return color.RGBA{
		R: uint8(uint32(c.R) * l / 255),
		G: uint8(uint32(c.G) * l / 255),
		B: uint8(uint32(c.B) * l / 255),
		A: 255,
	}
}
