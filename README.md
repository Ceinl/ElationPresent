# Intermezzo · Pop and encore

Two silent, independent camera beats. The first follows one pair of hands through a mask into a tabletop theatre. Its forty-eight panels become the room. The second is an eight-beat, looping solo on that stage. All geometry is original and editable. No SDK source, external media or baked frames are required in this tree.

## Local setup

Use Go 1.25, a POSIX shell and a separately authorized checkout of the private Elation SDK. The tested SDK commit is `7902053d5e39069ff6fe10b35d7a49179c2cc6b0`. FFmpeg with libx264 is optional for packaging. The render wrapper uses a temporary Go module and disables network downloads. Run the following from the scene directory. Choose a fresh output directory for each shot.

```sh
export ELATION_DIR="../elation"
SHOT=pop ./render.sh proof/pop 768 0 14 30 49 62 72 86 119
SHOT=dance ./render.sh proof/dance 768 0 13 32 42 61 80 95

SHOT=pop ./render.sh frames/pop 1280 all
SHOT=pop ./package.sh frames/pop Intermezzo-Pop.mp4
SHOT=dance ./render.sh frames/dance 1280 all
SHOT=dance ./package.sh frames/dance Intermezzo-Codex.mp4
```

The driver compiles a Direct Blueprint part library, reloads its GLB in memory, then poses and renders native Elation scenes. Each output contains the library and numbered PNGs. The 1280 by 720 setting uses two samples per axis. Encoding is 30 fps without interpolation. The default shot is `pop`.

## Add a performer

The dance cast is independent of the table transition. In `cast.go`, the `guest` mark has a nil draw function. Set that final field to your function name. The soloist automatically steps to the opposite mark when the guest is present. The solo nameplate then disappears. Adjust the position, yaw in degrees, uniform scale or timing offset in frames on the mark. Add any custom geometry through `addCompany` in the same file.

Create another Go file in the scene root with `package main` and a function with signature `func myPerformer(g group, n float64)`. Draw in local space with soles at Y=0, camera towards +Z, and a height around 3.4 units. Use the supplied group for all parts. The scene wraps the frame index into [0,96) and applies the mark as a native parent transform. A function can be exercised on its own by pointing the lead mark to it temporarily.

For simple pose tests use `g.flat("jade", v(0, 1, 0), 1, 2, 1)` inside that function. See `codex.go` for a complete performer with a local clock, grounded foot positions and independent upper-body turns. Keep any new part and material names unique. No other performer is implemented.

## Shot map

| Shot | Frames | Source and timing |
| --- | --- | --- |
| Pop | 0–36 | `performance.go` sets the reach, pinch and lift. The camera passes through the right eye opening. |
| Pop | 37–53 | `paper.go` opens the two tabletop leaves about their long hinges. |
| Pop | 54–85 | `panel` takes each tile through its own radial pose to the floor, walls or ceiling given by `site`. All 48 keep the same section IDs. |
| Pop | 86–119 | `smile.go` draws the grin and sweeps the tongue into the carpet with Direct Blueprint. |
| Dance | 0–95 | `cast.go` reuses the assembled room. `codex.go` stages two mirrored phrases at 12 frames per beat. The next beat is frame zero. |

The two shots are sampled timelines, with pose and paint evaluated by scene code. The exported part kits do not contain a single animation clip. Material changes are evaluated for each frame because the tested native clip API only targets translation, rotation and scale. The mouth, stage and lighting changes are separate authored geometry and materials. The burst is the same moving stock used for the tabletop and room. No simulated destruction or physics engine is involved.
