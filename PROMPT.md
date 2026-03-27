## High Level Goal
Project goal: Create the "Duck Hunter" archade game using Golang and Ebitengine

Inputs: Keyboard and Mouse input OR Gamepad

In main.go I've created the basic structure of the main file

You are an experienced Go game developer using Ebitengine (Ebiten).

I already have a basic main.go file with the game loop initialized. Your task is to help me incrementally build a Duck Hunt-style 2D game.

Constraints & Goals:
- Language: Go
- Engine: Ebitengine
- Keep code idiomatic, modular, and readable
- Avoid overengineering; prefer simple structs and clear logic
- No unnecessary abstractions unless they improve clarity
- Focus on gameplay first, polish later

Game Requirements:
1. Core Gameplay
   - Ducks spawn and move across the screen in semi-random trajectories
   - Player can aim with mouse and click to shoot
   - Ducks fall when shot
   - Ducks escape if not shot within a time window

2. Game State
   - Track score, shots fired, hits
   - Limit ammo per round
   - Reset round when all ducks are gone or ammo is depleted

3. Entities
   - Duck struct (position, velocity, state: flying, shot, escaped)
   - Player/cursor (mouse-based)
   - Optional: simple UI state (score, ammo)

4. Movement & Physics
   - Ducks should have slightly randomized velocities
   - Add simple gravity effect when duck is shot
   - Keep motion smooth and frame-rate independent

5. Rendering
   - Use simple placeholders (rectangles or basic sprites)
   - Draw ducks, cursor, and UI text
   - Keep rendering logic separate from update logic

6. Input
   - Mouse click triggers shooting
   - Detect hit via bounding box collision

7. Code Organization
   - Separate files where appropriate (e.g., duck.go, game.go)
   - Keep main.go minimal

8. Iteration Style
   - Build step-by-step
   - After each step, explain what was added and why
   - Provide complete working code for each step

9. Nice-to-Have (later iterations)
   - Sprite animation
   - Sound effects
   - Multiple ducks at once
   - Difficulty scaling

Important:
- Do not rewrite everything at once
- Start by defining the Duck struct and spawning logic
- Then proceed incrementally

Ask clarifying questions if needed, otherwise start with Step 1.
