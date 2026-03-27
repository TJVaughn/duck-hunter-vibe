package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DuckState represents the current state of a duck.
type DuckState int

const (
	DuckFlying  DuckState = iota
	DuckShot
	DuckFalling
	DuckLanded  // duck has hit the ground, waiting for dog
	DuckFleeing // duck is flying off-screen to escape
	DuckEscaped // fully gone
)

const (
	duckWidth    = 48
	duckHeight   = 48
	gravity      = 600.0  // pixels/sec²
	escapeTime   = 8.0    // seconds before duck starts fleeing
	fallSpeed    = 400.0  // initial downward speed when shot
	bulletSpeed  = 2800.0 // pixels/sec for lead calculation
	fleeSpeed    = 500.0  // speed when fleeing off-screen
)

// Duck represents a single duck entity.
type Duck struct {
	X, Y       float64
	VX, VY     float64
	State      DuckState
	Timer      float64 // time alive (for escape check)
	FallTimer  float64 // time since shot (for falling animation)
	Width      float64
	Height     float64
	bodyColor  color.RGBA
	wingColor  color.RGBA
	wingAngle  float64 // for wing flap animation
	wingDir    float64 // 1 or -1
}

// NewDuck creates a new duck with randomized spawn position and velocity.
// Ducks spawn from the left or right edge and fly across the screen.
func NewDuck() *Duck {
	d := &Duck{
		Width:  duckWidth,
		Height: duckHeight,
		State:  DuckFlying,
		bodyColor: color.RGBA{
			R: uint8(100 + rand.Intn(80)),
			G: uint8(60 + rand.Intn(60)),
			B: uint8(20 + rand.Intn(40)),
			A: 255,
		},
		wingAngle: 0,
		wingDir:   1,
	}

	// Accent color for wings (slightly different shade)
	d.wingColor = color.RGBA{
		R: d.bodyColor.R + 40,
		G: d.bodyColor.G + 30,
		B: d.bodyColor.B + 10,
		A: 255,
	}

	// Randomly spawn from left or right
	side := rand.Intn(2)
	if side == 0 {
		// Spawn from left
		d.X = -duckWidth
		d.VX = 150 + rand.Float64()*200 // move right
	} else {
		// Spawn from right
		d.X = gameWidth + duckWidth
		d.VX = -(150 + rand.Float64()*200) // move left
	}

	// Spawn at a random Y in the upper 60% of the screen
	d.Y = 80 + rand.Float64()*float64(gameHeight)*0.5

	// Slight vertical velocity for diagonal movement
	d.VY = -80 + rand.Float64()*160

	return d
}

// Update moves the duck each frame. dt is delta time in seconds.
func (d *Duck) Update(dt float64) {
	switch d.State {
	case DuckFlying:
		d.X += d.VX * dt
		d.Y += d.VY * dt
		d.Timer += dt

		// Bounce off top and bottom bounds (keep duck in play area)
		if d.Y < 40 {
			d.Y = 40
			d.VY = math.Abs(d.VY)
		}
		if d.Y > float64(gameHeight)*0.6 {
			d.Y = float64(gameHeight) * 0.6
			d.VY = -math.Abs(d.VY)
		}

		// Animate wings
		d.wingAngle += d.wingDir * dt * 8
		if d.wingAngle > 1.0 {
			d.wingDir = -1
		} else if d.wingAngle < -1.0 {
			d.wingDir = 1
		}

		// Check escape - start fleeing toward nearest edge
		if d.Timer >= escapeTime {
			d.State = DuckFleeing
			// Fly toward whichever horizontal edge is closer
			if d.X < gameWidth/2 {
				d.VX = -fleeSpeed
			} else {
				d.VX = fleeSpeed
			}
			d.VY = -fleeSpeed * 0.3 // fly slightly upward
		}

	case DuckShot:
		// Brief pause before falling
		d.FallTimer += dt
		if d.FallTimer > 0.3 {
			d.State = DuckFalling
			d.VX = 0
			d.VY = fallSpeed
		}

	case DuckFalling:
		d.VY += gravity * dt
		d.Y += d.VY * dt
		// Land on the ground
		groundY := float64(gameHeight) * 0.75
		if d.Y >= groundY {
			d.Y = groundY
			d.VY = 0
			d.State = DuckLanded
		}

	case DuckFleeing:
		d.X += d.VX * dt
		d.Y += d.VY * dt
		// Animate wings fast
		d.wingAngle += d.wingDir * dt * 14
		if d.wingAngle > 1.0 {
			d.wingDir = -1
		} else if d.wingAngle < -1.0 {
			d.wingDir = 1
		}
		// Mark escaped once off screen
		if d.X < -duckWidth*2 || d.X > gameWidth+duckWidth*2 || d.Y < -duckHeight*2 {
			d.State = DuckEscaped
		}
	}
}

// IsOffScreen returns true if the duck has left the play area.
func (d *Duck) IsOffScreen() bool {
	if d.State == DuckFlying {
		return d.X < -duckWidth*2 || d.X > gameWidth+duckWidth*2
	}
	if d.State == DuckEscaped {
		return true
	}
	return false
}

// LeadHitTest checks if the shot hits the duck, accounting for bullet travel time.
// The player must lead fast-moving ducks. The bullet originates from the bottom
// of the screen and takes time to reach the cursor's Y position.
func (d *Duck) LeadHitTest(px, py int) bool {
	if d.State != DuckFlying {
		return false
	}

	// Calculate bullet travel time based on distance from ground to cursor
	groundY := float64(gameHeight) * 0.75
	dist := groundY - float64(py)
	if dist < 0 {
		dist = 0
	}
	travelTime := dist / bulletSpeed

	// Where will the duck be when the bullet arrives?
	futureX := d.X + d.VX*travelTime
	futureY := d.Y + d.VY*travelTime

	// Check cursor against the duck's FUTURE position
	fx, fy := float64(px), float64(py)
	// Use a slightly generous hitbox to keep it fun
	hitW := d.Width * 0.7
	hitH := d.Height * 0.7
	return fx >= futureX-hitW/2 && fx <= futureX+hitW/2 &&
		fy >= futureY-hitH/2 && fy <= futureY+hitH/2
}

// Draw renders the duck on screen.
func (d *Duck) Draw(screen *ebiten.Image) {
	cx := float32(d.X)
	cy := float32(d.Y)
	w := float32(d.Width)
	h := float32(d.Height)

	switch d.State {
	case DuckFlying, DuckFleeing:
		d.drawFlying(screen, cx, cy, w, h)
	case DuckShot:
		d.drawShot(screen, cx, cy, w, h)
	case DuckFalling, DuckLanded:
		d.drawFalling(screen, cx, cy, w, h)
	}
}

func (d *Duck) drawFlying(screen *ebiten.Image, cx, cy, w, h float32) {
	// Body (ellipse approximated by a filled circle/rect combo)
	bodyW := w * 0.7
	bodyH := h * 0.5
	vector.DrawFilledRect(screen, cx-bodyW/2, cy-bodyH/2, bodyW, bodyH, d.bodyColor, true)

	// Head
	headR := float32(8)
	headX := cx + w*0.3
	if d.VX < 0 {
		headX = cx - w*0.3
	}
	headY := cy - h*0.15
	vector.DrawFilledCircle(screen, headX, headY, headR, color.RGBA{30, 120, 30, 255}, true)

	// Eye
	eyeX := headX + 3
	if d.VX < 0 {
		eyeX = headX - 3
	}
	vector.DrawFilledCircle(screen, eyeX, headY-2, 2, color.RGBA{255, 255, 255, 255}, true)

	// Beak
	beakX := headX + headR
	if d.VX < 0 {
		beakX = headX - headR - 6
	}
	vector.DrawFilledRect(screen, beakX, headY-2, 6, 4, color.RGBA{255, 165, 0, 255}, true)

	// Wings (animated)
	wingOffset := float32(d.wingAngle) * 10
	wingW := float32(14)
	wingH := float32(6)
	// Top wing
	vector.DrawFilledRect(screen, cx-wingW/2, cy-bodyH/2-wingH+wingOffset, wingW, wingH, d.wingColor, true)
	// Bottom wing hint
	vector.DrawFilledRect(screen, cx-wingW/2, cy+bodyH/2-wingOffset*0.5, wingW, wingH*0.6, d.wingColor, true)
}

func (d *Duck) drawShot(screen *ebiten.Image, cx, cy, w, h float32) {
	// Flash effect - duck turns white briefly
	flashColor := color.RGBA{255, 255, 200, 255}
	bodyW := w * 0.7
	bodyH := h * 0.5
	vector.DrawFilledRect(screen, cx-bodyW/2, cy-bodyH/2, bodyW, bodyH, flashColor, true)

	// "X" eyes
	headX := cx
	headY := cy - h*0.15
	vector.DrawFilledCircle(screen, headX, headY, 8, color.RGBA{200, 50, 50, 255}, true)
}

func (d *Duck) drawFalling(screen *ebiten.Image, cx, cy, w, h float32) {
	// Duck tumbling down
	bodyW := w * 0.5
	bodyH := h * 0.7
	deadColor := color.RGBA{d.bodyColor.R / 2, d.bodyColor.G / 2, d.bodyColor.B / 2, 200}
	vector.DrawFilledRect(screen, cx-bodyW/2, cy-bodyH/2, bodyW, bodyH, deadColor, true)

	// Legs sticking up
	vector.DrawFilledRect(screen, cx-4, cy-bodyH/2-8, 2, 8, color.RGBA{255, 165, 0, 200}, true)
	vector.DrawFilledRect(screen, cx+2, cy-bodyH/2-8, 2, 8, color.RGBA{255, 165, 0, 200}, true)
}
