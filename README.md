# Intermezzo · The empty chair

Private third review cut. A solitary viewer lifts a porcelain mask from a table. An empty red chair loses its edges. They settle on the floor in a shape that no light could cast.

This silent, 14-second scene uses only original geometry, materials and motion. All frames, including the moving strokes and their final wash, are rendered by Elation. This tree contains no SDK code or rendered movie. The separately distributed private SDK is required to render.

## Reproduce locally

Use Go 1.25, a POSIX shell and an authorized local checkout of Elation at `7902053d5e39069ff6fe10b35d7a49179c2cc6b0`. The optional MP4 step requires FFmpeg with libx264. Run these commands inside the scene checkout with fresh output paths.

```sh
export ELATION_DIR="../elation"
git -C "$ELATION_DIR" rev-parse HEAD
./render.sh proof 768 0 47 65 85 113 145 164 193 224 257 296 329 376
GRIP_REVIEW=1 ./render.sh grip 960 0 1 2 3
./render.sh frames 1280 all
./package.sh frames Intermezzo-v3-review.mp4
```

The render script builds a temporary Go module pointing to the local SDK with network downloads disabled. It writes two editable Blueprint part libraries, their GLBs and the requested PNGs. Each library is compiled and reloaded in memory. The scene places the parts in world space and builds the gloves for each pose. The driver uses four CPU workers. At 1280 by 720 it requests two samples per axis. A width divisible by 16 is recommended.

The timeline runs from 0000 to 0419 at 30 fps. Held exposures share one render. The MP4 command packages the delivered PNGs without interpolation. Grip review frames use four separate cameras around the same right-hand pose and are excluded from the film.

## Exposure sheet

| Frames | Action | Source |
| --- | --- | --- |
| 0–65 | Gaze lowers. The gloves settle on the temple pieces. | `performance.go`, `hands.go`, `fit.go` |
| 66–130 | The hands and mask move together. The eye opening frames the chair before the exposure closes. | `performance.go` |
| 131–163 | The room returns in the masked viewpoint. | `chair.go`, `representations.go` |
| 164–192 | Native voxel sampling of the chair in two grids at resolution 28, for the shell and the legs. | `representations.go` |
| 193–223 | Authored low-poly chair. The back switches from 24 sections to 8 and the legs from octagonal to square. | `chair.go` |
| 224–256 | Native wireframe of the same coarse chair. Room planes extend beyond the camera to keep interior diagonals out of the frame. | `representations.go` |
| 257–375 | The same mesh edges become moving solid strokes. The camera arcs sideways as the table sinks. The fine chair returns while the strokes detach and settle on white. | `representations.go` |
| 376–419 | Held shadow. The crease lines remain and the projected faces carry a muted wash. | `representations.go` |

The comparison camera stays fixed through frame 256. Regular shading uses the SDK studio rig, with one dominant key and a painted pool of light in the Blueprint surface textures. The reduction is an authored LOD under regular shading. The final shadow is an intentional deformation of the coarse chair, with a nonlinear change of width above the feet. The grip is hand posed, without rigid-body or cloth simulation.
