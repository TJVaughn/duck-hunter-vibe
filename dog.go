package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DogState represents what the dog is doing.
type DogState int

const (
	DogIdle    DogState = iota // sitting at ground level
	DogRunning                  // running to retrieve a fallen duck
	DogPickup                   // picking up the duck
	DogReturn                   // running back to start position
	DogPresent                  // holding duck up briefly
)

const (
	dogWidth    = 60
	dogHeight   = 40
	dogSpeed    = 500.0 // pixels/sec
	pickupTime  = 0.4   // seconds to "pick up" duck
	presentTime = 1.0   // seconds to show duck held up
	dogGroundY  = float64(gameHeight)*0.75 - dogHeight // sit on the ground line
)

// Dog is the retriever companion that fetches shot ducks.
type Dog struct {
	X, Y      float64
	HomeX     float64 // where the dog returns to
	State     DogState
	TargetX   float64 // where the fallen duck is
	TargetY   float64
	Timer     float64
	FacingRight bool

	// Animation
	legPhase    float64
	tailWag     float64
	tailDir     float64
}

// NewDog creates a dog positioned at the bottom-center of the screen.
func NewDog() *Dog {
	homeX := float64(gameWidth) / 2
	return &Dog{
		X:           homeX,
		Y:           dogGroundY,
		HomeX:       homeX,
		State:       DogIdle,
		FacingRight: true,
		tailDir:     1,
	}
}

// SendToFetch tells the dog to go retrieve a duck at the given position.
// Returns false if the dog is already busy.
func (d *Dog) SendToFetch(x, y float64) bool {
	if d.State != DogIdle {
		return false
	}
	d.State = DogRunning
	d.TargetX = x
	// Dog runs along the ground, then we adjust Y at pickup
	d.TargetY = dogGroundY
	d.Timer = 0
	d.FacingRight = x > d.X
	return true
}

// IsBusy returns true if the dog is currently fetching.
func (d *Dog) IsBusy() bool {
	return d.State != DogIdle
}

// Update moves the dog each frame.
func (d *Dog) Update(dt float64) {
	// Animate tail wag always
	d.tailWag += d.tailDir * dt * 10
	if d.tailWag > 1 {
		d.tailDir = -1
	} else if d.tailWag < -1 {
		d.tailDir = 1
	}

	switch d.State {
	case DogIdle:
		// Just sit there, wag tail

	case DogRunning:
		// Move toward target X
		d.legPhase += dt * 12
		dx := d.TargetX - d.X
		if math.Abs(dx) < 10 {
			d.State = DogPickup
			d.Timer = 0
		} else {
			dir := 1.0
			if dx < 0 {
				dir = -1.0
			}
			d.X += dir * dogSpeed * dt
			d.FacingRight = dir > 0
		}

	case DogPickup:
		d.Timer += dt
		if d.Timer >= pickupTime {
			d.State = DogReturn
			d.FacingRight = d.HomeX > d.X
		}

	case DogReturn:
		d.legPhase += dt * 12
		dx := d.HomeX - d.X
		if math.Abs(dx) < 10 {
			d.X = d.HomeX
			d.State = DogPresent
			d.Timer = 0
		} else {
			dir := 1.0
			if dx < 0 {
				dir = -1.0
			}
			d.X += dir * dogSpeed * dt
			d.FacingRight = dir > 0
		}

	case DogPresent:
		d.Timer += dt
		if d.Timer >= presentTime {
			d.State = DogIdle
		}
	}
}

// Draw renders the dog.
func (d *Dog) Draw(screen *ebiten.Image) {
	cx := float32(d.X)
	cy := float32(d.Y)

	// Direction multiplier
	dirMul := float32(1)
	if !d.FacingRight {
		dirMul = -1
	}

	// Colors
	bodyColor := color.RGBA{160, 120, 60, 255}  // golden retriever-ish
	darkColor := color.RGBA{130, 95, 45, 255}
	bellyColor := color.RGBA{200, 170, 100, 255}
	noseColor := color.RGBA{40, 30, 20, 255}
	earColor := color.RGBA{120, 85, 35, 255}

	// Leg animation offset
	legAnim := float32(0)
	if d.State == DogRunning || d.State == DogReturn {
		legAnim = float32(math.Sin(d.legPhase)) * 8
	}

	// Body
	bodyW := float32(50)
	bodyH := float32(22)
	vector.DrawFilledRect(screen, cx-bodyW/2, cy-bodyH/2, bodyW, bodyH, bodyColor, true)

	// Belly
	vector.DrawFilledRect(screen, cx-bodyW/3, cy+2, bodyW*0.5, bodyH*0.3, bellyColor, true)

	// Legs (4 legs, animated)
	legW := float32(6)
	legH := float32(16)

	// Front legs
	vector.DrawFilledRect(screen, cx+dirMul*15-legW/2, cy+bodyH/2-2+legAnim, legW, legH, darkColor, true)
	vector.DrawFilledRect(screen, cx+dirMul*10-legW/2, cy+bodyH/2-2-legAnim, legW, legH, darkColor, true)
	// Back legs
	vector.DrawFilledRect(screen, cx-dirMul*15-legW/2, cy+bodyH/2-2-legAnim, legW, legH, darkColor, true)
	vector.DrawFilledRect(screen, cx-dirMul*18-legW/2, cy+bodyH/2-2+legAnim, legW, legH, darkColor, true)

	// Paws
	pawColor := color.RGBA{140, 105, 50, 255}
	vector.DrawFilledRect(screen, cx+dirMul*15-legW/2-1, cy+bodyH/2+legH-4+legAnim, legW+2, 4, pawColor, true)
	vector.DrawFilledRect(screen, cx+dirMul*10-legW/2-1, cy+bodyH/2+legH-4-legAnim, legW+2, 4, pawColor, true)
	vector.DrawFilledRect(screen, cx-dirMul*15-legW/2-1, cy+bodyH/2+legH-4-legAnim, legW+2, 4, pawColor, true)
	vector.DrawFilledRect(screen, cx-dirMul*18-legW/2-1, cy+bodyH/2+legH-4+legAnim, legW+2, 4, pawColor, true)

	// Head
	headR := float32(12)
	headX := cx + dirMul*bodyW/2
	headY := cy - 6
	vector.DrawFilledCircle(screen, headX, headY, headR, bodyColor, true)

	// Snout
	snoutX := headX + dirMul*10
	vector.DrawFilledCircle(screen, snoutX, headY+2, 7, bellyColor, true)

	// Nose
	vector.DrawFilledCircle(screen, snoutX+dirMul*4, headY+1, 3, noseColor, true)

	// Eyes
	eyeX := headX + dirMul*5
	vector.DrawFilledCircle(screen, eyeX, headY-3, 3, color.RGBA{255, 255, 255, 255}, true)
	vector.DrawFilledCircle(screen, eyeX+dirMul*1, headY-3, 1.5, color.RGBA{40, 30, 20, 255}, true)

	// Ears (floppy)
	earX := headX - dirMul*4
	vector.DrawFilledRect(screen, earX-4, headY-headR+2, 8, 14, earColor, true)

	// Tail (wagging)
	tailWagOffset := float32(d.tailWag) * 6
	tailX := cx - dirMul*bodyW/2
	tailBaseY := cy - bodyH/4
	vector.StrokeLine(screen, tailX, tailBaseY, tailX-dirMul*12, tailBaseY-14+tailWagOffset, 4, bodyColor, true)
	// Tail tip
	vector.DrawFilledCircle(screen, tailX-dirMul*12, tailBaseY-14+tailWagOffset, 4, bellyColor, true)

	// If presenting, show duck held in mouth
	if d.State == DogPresent || d.State == DogPickup {
		duckColor := color.RGBA{140, 100, 40, 200}
		duckX := snoutX + dirMul*6
		duckY := headY + 4
		vector.DrawFilledRect(screen, duckX-8, duckY-5, 16, 10, duckColor, true)
		// Duck wing
		vector.DrawFilledRect(screen, duckX-4, duckY-8, 8, 4, color.RGBA{160, 120, 50, 200}, true)
	}

	// Idle: sitting posture adjustment
	if d.State == DogIdle {
		// Draw a little tongue if idle
		tongueX := snoutX + dirMul*2
		tongueY := headY + 6
		vector.DrawFilledRect(screen, tongueX-2, tongueY, 4, 6, color.RGBA{220, 100, 100, 255}, true)
	}
}
