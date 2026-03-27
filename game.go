package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
)

// GamePhase represents the current phase of the game.
type GamePhase int

const (
	PhaseTitle GamePhase = iota
	PhasePlaying
	PhasePaused
	PhaseRoundOver
	PhaseGameOver
)

const (
	maxAmmo          = 3
	maxRounds        = 10
	baseDucks        = 2     // ducks in round 1
	spawnDelay       = 0.8   // seconds between duck spawns
	reloadTime       = 1.0   // seconds to reload one shell
	stickSensitivity = 800.0 // pixels/sec for gamepad aiming
)

// Game holds all game state.
type Game struct {
	phase      GamePhase
	ducks      []*Duck
	dog        *Dog
	score      int
	round      int
	ammo       int
	shotsFired int
	hits       int

	// Timing
	lastTime   time.Time
	spawnTimer float64
	ducksLeft  int // ducks remaining to spawn this round
	roundDelay float64

	// Reload
	reloading   bool
	reloadTimer float64

	// Cursor (float for smooth gamepad aiming)
	cursorX, cursorY       int
	aimX, aimY             float64
	useGamepad             bool
	lastMouseX, lastMouseY int // raw mouse hw position

	// Font
	fontFace *text.GoTextFaceSource

	// Visual feedback
	shotFlashes []ShotFlash

	// Gamepad
	gamepadIDs map[ebiten.GamepadID]struct{}
	gpIDsBuf   []ebiten.GamepadID
}

// ShotFlash is a brief visual indicator where the player clicked.
type ShotFlash struct {
	X, Y  float64
	Timer float64
	Hit   bool
}

const shotFlashDuration = 0.4

// NewGame creates and initializes a new game.
func NewGame() *Game {
	g := &Game{
		phase:      PhaseTitle,
		lastTime:   time.Now(),
		gamepadIDs: map[ebiten.GamepadID]struct{}{},
		aimX:       gameWidth / 2,
		aimY:       gameHeight / 2,
	}

	// Load font
	s, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		panic(err)
	}
	g.fontFace = s

	return g
}

func (g *Game) startNewGame() {
	g.score = 0
	g.round = 0
	g.shotsFired = 0
	g.hits = 0
	g.dog = NewDog()
	g.phase = PhasePlaying
	g.startNewRound()
}

func (g *Game) startNewRound() {
	g.round++
	if g.round > maxRounds {
		g.phase = PhaseGameOver
		return
	}

	g.phase = PhasePlaying
	numDucks := baseDucks + g.round/2
	g.ammo = maxAmmo
	g.ducks = nil
	g.ducksLeft = numDucks
	g.spawnTimer = 0.5
	g.roundDelay = 0
	g.reloading = false
	g.reloadTimer = 0
}

// --- Gamepad helpers ---

func (g *Game) updateGamepads() {
	// Track connections/disconnections
	g.gpIDsBuf = inpututil.AppendJustConnectedGamepadIDs(g.gpIDsBuf[:0])
	for _, id := range g.gpIDsBuf {
		g.gamepadIDs[id] = struct{}{}
	}
	for id := range g.gamepadIDs {
		if inpututil.IsGamepadJustDisconnected(id) {
			delete(g.gamepadIDs, id)
		}
	}
}

// updateCursor handles aiming via mouse or gamepad left stick.
func (g *Game) updateCursor(dt float64) {
	// Check if any gamepad has significant stick input
	stickUsed := false
	for id := range g.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			lx := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
			ly := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
			// Dead zone
			if lx > 0.15 || lx < -0.15 || ly > 0.15 || ly < -0.15 {
				g.aimX += lx * stickSensitivity * dt
				g.aimY += ly * stickSensitivity * dt
				stickUsed = true
				g.useGamepad = true
				break
			}
		}
	}

	// Clamp aim to screen
	if g.aimX < 0 {
		g.aimX = 0
	}
	if g.aimX > gameWidth {
		g.aimX = gameWidth
	}
	if g.aimY < 0 {
		g.aimY = 0
	}
	if g.aimY > gameHeight {
		g.aimY = gameHeight
	}

	// If mouse hardware position changed, switch back to mouse aiming
	mx, my := ebiten.CursorPosition()
	if !stickUsed && (mx != g.lastMouseX || my != g.lastMouseY) {
		g.useGamepad = false
		g.aimX = float64(mx)
		g.aimY = float64(my)
	}
	g.lastMouseX = mx
	g.lastMouseY = my

	// Set the effective cursor position
	if g.useGamepad {
		g.cursorX = int(g.aimX)
		g.cursorY = int(g.aimY)
	} else {
		g.cursorX = mx
		g.cursorY = my
	}
}

// isShootJustPressed returns true if the player just pressed shoot (mouse left click or gamepad right trigger).
func (g *Game) isShootJustPressed() bool {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	for id := range g.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonFrontBottomRight) {
				return true
			}
		}
	}
	return false
}

// isReloadJustPressed returns true if the player just pressed reload (mouse right click or gamepad right bumper).
func (g *Game) isReloadJustPressed() bool {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		return true
	}
	for id := range g.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonFrontTopRight) {
				return true
			}
		}
	}
	return false
}

// isConfirmJustPressed returns true for any "confirm" action (left click, gamepad A button).
func (g *Game) isConfirmJustPressed() bool {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	for id := range g.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom) {
				return true
			}
		}
	}
	return false
}

// isPauseJustPressed returns true if the player pressed Enter or the gamepad Start button.
func (g *Game) isPauseJustPressed() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return true
	}
	for id := range g.gamepadIDs {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterRight) {
				return true
			}
		}
	}
	return false
}

// Update handles game logic each frame.
func (g *Game) Update() error {
	now := time.Now()
	dt := now.Sub(g.lastTime).Seconds()
	g.lastTime = now
	if dt > 0.05 {
		dt = 0.05
	}

	g.updateGamepads()
	g.updateCursor(dt)

	switch g.phase {
	case PhaseTitle:
		if g.isConfirmJustPressed() {
			g.startNewGame()
		}

	case PhasePlaying:
		if g.isPauseJustPressed() {
			g.phase = PhasePaused
		} else {
			g.updatePlaying(dt)
		}

	case PhasePaused:
		if g.isPauseJustPressed() {
			g.phase = PhasePlaying
		}

	case PhaseRoundOver:
		// Wait for dog to finish fetching before transitioning
		if g.dog != nil {
			g.dog.Update(dt)
		}
		if g.dog == nil || !g.dog.IsBusy() {
			g.roundDelay += dt
			if g.roundDelay > 2.0 {
				g.startNewRound()
			}
		}

	case PhaseGameOver:
		if g.isConfirmJustPressed() {
			g.phase = PhaseTitle
		}
	}

	return nil
}

func (g *Game) updatePlaying(dt float64) {
	// Spawn ducks
	if g.ducksLeft > 0 {
		g.spawnTimer -= dt
		if g.spawnTimer <= 0 {
			g.ducks = append(g.ducks, NewDuck())
			g.ducksLeft--
			g.spawnTimer = spawnDelay
		}
	}

	// Handle reload
	if g.reloading {
		g.reloadTimer += dt
		if g.reloadTimer >= reloadTime {
			g.reloading = false
			g.reloadTimer = 0
			if g.ammo < maxAmmo {
				g.ammo++
			}
		}
	}

	// Start reload on right click / RB (only if not already reloading and not at max ammo)
	if g.isReloadJustPressed() && !g.reloading && g.ammo < maxAmmo {
		g.reloading = true
		g.reloadTimer = 0
	}

	// Handle shooting (can't shoot while reloading)
	if g.isShootJustPressed() && g.ammo > 0 && !g.reloading {
		g.ammo--
		g.shotsFired++
		hit := false

		for _, d := range g.ducks {
			if d.LeadHitTest(g.cursorX, g.cursorY) {
				d.State = DuckShot
				d.VX = 0
				d.VY = 0
				g.score += 100
				g.hits++
				hit = true
				break
			}
		}

		g.shotFlashes = append(g.shotFlashes, ShotFlash{
			X:     float64(g.cursorX),
			Y:     float64(g.cursorY),
			Timer: shotFlashDuration,
			Hit:   hit,
		})
	}

	// Update ducks
	for _, d := range g.ducks {
		d.Update(dt)
	}

	// Send dog to fetch landed ducks
	for _, d := range g.ducks {
		if d.State == DuckLanded && g.dog != nil && !g.dog.IsBusy() {
			g.dog.SendToFetch(d.X, d.Y)
			d.State = DuckEscaped // mark as handled (remove from field)
		}
	}

	// Update dog
	if g.dog != nil {
		g.dog.Update(dt)
	}

	// Remove off-screen / handled ducks
	alive := g.ducks[:0]
	for _, d := range g.ducks {
		if !d.IsOffScreen() {
			alive = append(alive, d)
		}
	}
	g.ducks = alive

	// Update shot flashes
	activeFlashes := g.shotFlashes[:0]
	for i := range g.shotFlashes {
		g.shotFlashes[i].Timer -= dt
		if g.shotFlashes[i].Timer > 0 {
			activeFlashes = append(activeFlashes, g.shotFlashes[i])
		}
	}
	g.shotFlashes = activeFlashes

	// Check round over conditions
	allDucksGone := g.ducksLeft <= 0 && len(g.ducks) == 0
	if allDucksGone && (g.dog == nil || !g.dog.IsBusy()) {
		g.phase = PhaseRoundOver
	}

	// Out of ammo with no reloading and no active ducks
	if g.ammo <= 0 && !g.reloading {
		hasActive := false
		for _, d := range g.ducks {
			if d.State == DuckFlying || d.State == DuckFleeing ||
				d.State == DuckShot || d.State == DuckFalling || d.State == DuckLanded {
				hasActive = true
				break
			}
		}
		if !hasActive && g.ducksLeft <= 0 && (g.dog == nil || !g.dog.IsBusy()) {
			g.phase = PhaseRoundOver
		}
	}
}

// Draw renders everything.
func (g *Game) Draw(screen *ebiten.Image) {
	drawSkyBackground(screen)

	switch g.phase {
	case PhaseTitle:
		g.drawTitle(screen)
	case PhasePlaying, PhaseRoundOver:
		g.drawGameplay(screen)
	case PhasePaused:
		g.drawGameplay(screen)
		g.drawPause(screen)
	case PhaseGameOver:
		g.drawGameOver(screen)
	}

	if g.phase == PhasePlaying || g.phase == PhasePaused {
		g.drawCrosshair(screen)
	}
}

func drawSkyBackground(screen *ebiten.Image) {
	h := gameHeight
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h)
		r := uint8(25 + t*40)
		gv := uint8(100 + t*80)
		b := uint8(180 - t*60)
		vector.DrawFilledRect(screen, 0, float32(y), gameWidth, 1,
			color.RGBA{r, gv, b, 255}, false)
	}

	// Ground
	groundY := float32(gameHeight) * 0.75
	vector.DrawFilledRect(screen, 0, groundY, gameWidth, float32(gameHeight)-groundY,
		color.RGBA{34, 120, 34, 255}, false)

	// Grass tufts
	grassColor := color.RGBA{28, 100, 28, 255}
	for x := float32(0); x < gameWidth; x += 20 {
		gh := float32(8 + rand.Intn(12))
		vector.DrawFilledRect(screen, x, groundY-gh, 4, gh, grassColor, false)
	}
}

func (g *Game) drawTitle(screen *ebiten.Image) {
	titleFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   96,
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(gameWidth/2-280, gameHeight/3)
	op.ColorScale.ScaleWithColor(color.RGBA{255, 220, 50, 255})
	text.Draw(screen, "DUCK HUNTER", titleFace, op)

	subFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   32,
	}
	op2 := &text.DrawOptions{}
	op2.GeoM.Translate(gameWidth/2-200, gameHeight/2+40)
	op2.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 220})
	text.Draw(screen, "Click or press A to start!", subFace, op2)

	// Controls help
	helpFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   22,
	}
	controls := []string{
		"Mouse: Aim & Left Click to Shoot",
		"Right Click or RB: Reload (1s)",
		"Gamepad: Right Trigger to Shoot",
		"Enter or Start: Pause",
	}
	for i, line := range controls {
		op3 := &text.DrawOptions{}
		op3.GeoM.Translate(gameWidth/2-180, gameHeight/2+120+float64(i)*30)
		op3.ColorScale.ScaleWithColor(color.RGBA{200, 200, 200, 180})
		text.Draw(screen, line, helpFace, op3)
	}
}

func (g *Game) drawGameplay(screen *ebiten.Image) {
	// Draw ducks
	for _, d := range g.ducks {
		d.Draw(screen)
	}

	// Draw dog
	if g.dog != nil {
		g.dog.Draw(screen)
	}

	// Draw shot flashes
	for _, f := range g.shotFlashes {
		alpha := uint8(255 * (f.Timer / shotFlashDuration))
		r := float32(15 + 20*(1-f.Timer/shotFlashDuration))
		c := color.RGBA{255, 255, 100, alpha}
		if !f.Hit {
			c = color.RGBA{200, 200, 200, alpha}
		}
		vector.DrawFilledCircle(screen, float32(f.X), float32(f.Y), r, c, true)
	}

	g.drawHUD(screen)
}

func (g *Game) drawHUD(screen *ebiten.Image) {
	hudFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   28,
	}

	// Score
	op := &text.DrawOptions{}
	op.GeoM.Translate(30, 30)
	op.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 255})
	text.Draw(screen, fmt.Sprintf("Score: %d", g.score), hudFace, op)

	// Round
	op2 := &text.DrawOptions{}
	op2.GeoM.Translate(30, 65)
	op2.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 255})
	text.Draw(screen, fmt.Sprintf("Round: %d/%d", g.round, maxRounds), hudFace, op2)

	// Ammo - draw as shell icons
	ammoY := float32(110)
	for i := 0; i < maxAmmo; i++ {
		x := float32(35 + i*30)
		if i < g.ammo {
			// Full shell
			vector.DrawFilledRect(screen, x, ammoY, 8, 22, color.RGBA{180, 50, 50, 255}, true)
			vector.DrawFilledRect(screen, x-1, ammoY+22, 10, 6, color.RGBA{200, 170, 50, 255}, true)
		} else {
			// Empty shell (outline only)
			vector.DrawFilledRect(screen, x, ammoY, 8, 22, color.RGBA{80, 80, 80, 120}, true)
		}
	}

	// Reload indicator
	if g.reloading {
		reloadBarX := float32(30)
		reloadBarY := float32(145)
		reloadBarW := float32(90)
		reloadBarH := float32(10)
		progress := float32(g.reloadTimer / reloadTime)

		// Background
		vector.DrawFilledRect(screen, reloadBarX, reloadBarY, reloadBarW, reloadBarH,
			color.RGBA{60, 60, 60, 200}, true)
		// Fill
		vector.DrawFilledRect(screen, reloadBarX, reloadBarY, reloadBarW*progress, reloadBarH,
			color.RGBA{100, 200, 255, 255}, true)
		// Label
		reloadFace := &text.GoTextFace{
			Source: g.fontFace,
			Size:   16,
		}
		rop := &text.DrawOptions{}
		rop.GeoM.Translate(float64(reloadBarX), float64(reloadBarY+reloadBarH+4))
		rop.ColorScale.ScaleWithColor(color.RGBA{100, 200, 255, 220})
		text.Draw(screen, "RELOADING...", reloadFace, rop)
	}

	// Accuracy
	if g.shotsFired > 0 {
		acc := float64(g.hits) / float64(g.shotsFired) * 100
		op3 := &text.DrawOptions{}
		op3.GeoM.Translate(gameWidth-250, 30)
		op3.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 200})
		text.Draw(screen, fmt.Sprintf("Accuracy: %.0f%%", acc), hudFace, op3)
	}
}

func (g *Game) drawCrosshair(screen *ebiten.Image) {
	cx := float32(g.cursorX)
	cy := float32(g.cursorY)
	crosshairColor := color.RGBA{255, 50, 50, 220}

	if g.reloading {
		crosshairColor = color.RGBA{100, 150, 255, 180} // blue while reloading
	}

	vector.StrokeCircle(screen, cx, cy, 18, 2, crosshairColor, true)
	vector.DrawFilledCircle(screen, cx, cy, 3, crosshairColor, true)
	vector.StrokeLine(screen, cx-24, cy, cx-8, cy, 2, crosshairColor, true)
	vector.StrokeLine(screen, cx+8, cy, cx+24, cy, 2, crosshairColor, true)
	vector.StrokeLine(screen, cx, cy-24, cx, cy-8, 2, crosshairColor, true)
	vector.StrokeLine(screen, cx, cy+8, cx, cy+24, 2, crosshairColor, true)
}

func (g *Game) drawGameOver(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, gameWidth, gameHeight, color.RGBA{0, 0, 0, 150}, false)

	titleFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   80,
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(gameWidth/2-260, gameHeight/3-40)
	op.ColorScale.ScaleWithColor(color.RGBA{255, 80, 80, 255})
	text.Draw(screen, "GAME OVER", titleFace, op)

	statsFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   36,
	}
	op2 := &text.DrawOptions{}
	op2.GeoM.Translate(gameWidth/2-120, gameHeight/2)
	op2.ColorScale.ScaleWithColor(color.RGBA{255, 220, 50, 255})
	text.Draw(screen, fmt.Sprintf("Final Score: %d", g.score), statsFace, op2)

	if g.shotsFired > 0 {
		acc := float64(g.hits) / float64(g.shotsFired) * 100
		op3 := &text.DrawOptions{}
		op3.GeoM.Translate(gameWidth/2-100, gameHeight/2+60)
		op3.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 200})
		text.Draw(screen, fmt.Sprintf("Accuracy: %.0f%%", acc), statsFace, op3)
	}

	subFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   28,
	}
	op4 := &text.DrawOptions{}
	op4.GeoM.Translate(gameWidth/2-140, gameHeight*0.7)
	op4.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 180})
	text.Draw(screen, "Click to return to title", subFace, op4)
}

func (g *Game) drawPause(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, gameWidth, gameHeight, color.RGBA{0, 0, 0, 150}, false)

	titleFace := &text.GoTextFace{
		Source: g.fontFace,
		Size:   80,
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(gameWidth/2-160, gameHeight/2-40)
	op.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 255})
	text.Draw(screen, "PAUSED", titleFace, op)
}

// Layout returns the game's logical screen dimensions.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return gameWidth, gameHeight
}
