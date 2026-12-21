// 09_gaming: ゲーミング PC 風に、虹色の光り方をいくつか順番に切り替えて表示します。
//
//  1. 虹色が横に流れるウェーブ
//  2. 中心から広がる虹色の波紋
//  3. 外周を虹色の光が 2 つ追いかけ合うチェイス
//  4. 色を変えながら全体がゆっくり明滅するブリージング
package main

import (
	"image/color"
	"math"
	"time"

	"esp32-s3-matrix-tinygo-examples/board"
	"esp32-s3-matrix-tinygo-examples/matrix"
)

const (
	brightness = 16                    // 全体の輝度（0〜board.MaxBrightness）
	frame      = 20 * time.Millisecond // 1 フレームの長さ
	modeFrames = 400                   // 1 つのモードを表示するフレーム数（約 9 秒）
)

// mode は t フレーム目の画面を描画します。
type mode func(m *matrix.Matrix, t int)

var modes = []mode{wave, ripple, chase, breathe}

// dist は各ピクセルの中心からの距離（ピクセル単位 x16）です。
var dist [board.Height][board.Width]uint8

// ring は外周 28 ピクセルの座標を時計回りに並べたものです。
var ring [][2]int16

func init() {
	for y := 0; y < board.Height; y++ {
		for x := 0; x < board.Width; x++ {
			dx, dy := float64(x)-3.5, float64(y)-3.5
			dist[y][x] = uint8(math.Sqrt(dx*dx+dy*dy) * 16)
		}
	}
	for x := int16(0); x < 7; x++ {
		ring = append(ring, [2]int16{x, 0})
	}
	for y := int16(0); y < 7; y++ {
		ring = append(ring, [2]int16{7, y})
	}
	for x := int16(7); x > 0; x-- {
		ring = append(ring, [2]int16{x, 7})
	}
	for y := int16(7); y > 0; y-- {
		ring = append(ring, [2]int16{0, y})
	}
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

	for t := 0; ; t++ {
		modes[(t/modeFrames)%len(modes)](m, t)
		m.Display()
		time.Sleep(frame)
	}
}

// wave: 虹色が斜めに速く流れます。
func wave(m *matrix.Matrix, t int) {
	for y := int16(0); y < 8; y++ {
		for x := int16(0); x < 8; x++ {
			m.SetPixel(x, y, matrix.Wheel(uint8(int(x)*24+int(y)*8-t*6)))
		}
	}
}

// ripple: 中心から外へ虹色の輪が広がります。
func ripple(m *matrix.Matrix, t int) {
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			m.SetPixel(int16(x), int16(y), matrix.Wheel(uint8(int(dist[y][x])*3-t*8)))
		}
	}
}

// chase: 外周を尾を引いた光が 2 つ回り、内側は暗い虹色が流れます。
func chase(m *matrix.Matrix, t int) {
	const tail = 10
	for y := int16(0); y < 8; y++ {
		for x := int16(0); x < 8; x++ {
			m.SetPixel(x, y, scale(matrix.Wheel(uint8(int(dist[y][x])*3+t*4)), 40))
		}
	}
	n := len(ring)
	head := t / 2 % n
	for i, p := range ring {
		// 一番近い光の頭からどれだけ後ろにいるか
		behind := (head - i + n) % n
		if b2 := (head + n/2 - i + n) % n; b2 < behind {
			behind = b2
		}
		if behind >= tail {
			continue
		}
		level := uint8(255 - behind*255/tail)
		m.SetPixel(p[0], p[1], scale(matrix.Wheel(uint8(i*256/n+t*3)), level))
	}
}

// breathe: 色相を回しながら全体がゆっくり明るくなったり暗くなったりします。
func breathe(m *matrix.Matrix, t int) {
	phase := t * 4 % 512
	if phase > 255 {
		phase = 511 - phase
	}
	c := scale(matrix.Wheel(uint8(t*2)), uint8(phase))
	for y := int16(0); y < 8; y++ {
		for x := int16(0); x < 8; x++ {
			m.SetPixel(x, y, c)
		}
	}
}

// scale は色 c を明るさ level（0〜255）倍にします。
// 暗い側の変化が自然に見えるよう、明るさは 2 乗してから掛けます。
func scale(c color.RGBA, level uint8) color.RGBA {
	l := uint32(level) * uint32(level) / 255
	return color.RGBA{
		R: uint8(uint32(c.R) * l / 255),
		G: uint8(uint32(c.G) * l / 255),
		B: uint8(uint32(c.B) * l / 255),
		A: 255,
	}
}
