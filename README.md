# Intermezzo

A 36-second first-person short. A performer puts on a mask and stops mid-gesture. You lift the mask away and put it on. The room passes through several representations of the same pose before coming apart along its own triangle edges. A wind-up jester bursts out of a box on white. A one-eyed toy rocket draws a theatre for a masked hare, a dancing fish and a long-necked tenor.

This repository contains the complete **scene source**. All the shapes, surface artwork, gestures, cameras, effects, and lettering are generated locally from the files here. There are no downloaded models, runtime asset URLs, or stock sounds. The film is silent.

## Requirements

- Go 1.25, a POSIX shell, and an existing, authorized local checkout of the **private Elation SDK**. The tested SDK revision is `7902053d5e39069ff6fe10b35d7a49179c2cc6b0`. The public scene source is available to read and edit. Rendering requires access to the SDK, which is distributed separately.
- FFmpeg with libx264 for optional MP4 packaging. Elation renders all visual frames. FFmpeg encodes the PNG sequence without generating or interpolating frames.
- A 64-bit machine with enough memory for four concurrent CPU renders. A full render uses 1280 by 720 output and requests two samples per axis. The pixel-art path uses its own sampling grid.

## Run

From the scene checkout, set the path to your existing SDK checkout. The following layout puts both checkouts in the same parent directory.

```sh
export ELATION_DIR="../elation"
git -C "$ELATION_DIR" rev-parse HEAD
./render.sh proof 640 0 62 94 118 146 217 249 270 301 324 336 352 388 408 420 432 446 481 507 561 628 667 719 759 807 885 932 973 1059
GRIP_REVIEW=1 ./render.sh grip 960 0 1 2 3
./render.sh frames 1280 all
./package.sh frames Intermezzo-v2.mp4
```

Use fresh output directories. The script builds a temporary Go module with a local replacement for the SDK and disables module downloads. The output includes the three editable Blueprint kits, their compiled GLBs and the requested PNGs. Each kit is a library of parts in local coordinates. To see them assembled and animated, render a frame. The Go timeline places the reloaded geometry in native animation scenes. There is no single baked GLB clip for the film.

Frames run from 0000 to 1079 inclusive at 30 fps. The script reuses identical held exposures. For a local test, pass a width divisible by 16 and a list of frame numbers instead of `all`. Use 1280 for final comparisons.

The optional `GRIP_REVIEW` command renders just the glove and the mask. Frames 0 and 1 show the same grip from opposite sides. Frame 2 shows the pivot grip and frame 3 the catch after the turn. Use a separate directory for these views.

## Scene guide

| Source | What to edit |
| --- | --- |
| `blueprint.go` | Direct Blueprint shapes, paired mask apertures, profile rings, face and wall textures, materials and tessellation |
| `performance.go` | Camera, stage, arm and torso movement, face alignment, frozen pose and handoff |
| `hands.go`, `fit.go` | Glove control points, finger curls, rim contacts and grip inspection cameras |
| `representations.go` | Exposure holds, changes of representation, voxel sampling and triangle breakup |
| `carnival.go` | Wind-up box, spring, masked jester, flying panels, fireworks and toy rocket |
| `theatre.go` | Moving curtains, light trail, folding stage and trapdoors |
| `troupe.go` | Three animals, choreography, crown and closing word |
| `main.go` | Blueprint build and reload, scene evaluation, CPU rendering and PNG output |

## Exposure sheet

| Frames | Treatment |
| --- | --- |
| 0–144 | The performer reaches, lifts the mask to the face and stops mid-gesture after releasing it. |
| 145–323 | The viewer takes the mask by its edges, pivots it on the gold knob, catches it and raises it to the lens. |
| 324–335 | The unmasked performer stays frozen. Pose and camera are locked for the comparisons. |
| 336–351 | Native voxel geometry from two separate grids at resolution 41, one for the performer and one for the table, both from LOD 2. The surrounding room stays solid. |
| 352–367 | Native low-poly reduction and paint baking on the full scene. |
| 368–407 | Authored LOD 0, 1, 2, then 1 in regular shading. The held scenes contain 10,732, 4,664 and 1,892 drawn triangles. The levels change profile tessellation, folds and small parts independently of renderer style. |
| 408–445 | Native ink, pixel art and papercraft. Papercraft changes geometry. Some representations lose fine facial paint. |
| 446–465 | Native wireframe on LOD 1. |
| 466–506 | The posed triangles separate, spin and shrink in world space. Native wireframe draws their moving edges. |
| 507–517 | White room. |
| 518–655 | The wind-up box lands, the crank turns and the jester springs out. |
| 656–772 | Box panels fly apart. The rocket traces the marquee as the walls, curtains and floor change. |
| 773–949 | A fish grows legs, a masked rabbit emerges from a hat and a bird stretches to full height. |
| 950–1079 | The stage folds away. The eye takes the place of the O and the crown lands on the A. |

The sampled Go timeline uses explicit poses and deterministic effects. The wrist and finger curves share contact points with the mask. The glove surfaces are built through Direct Blueprint at each pose. Contacts are staged by hand without collision simulation. The voxel pass deliberately trades fine detail for large blocks. Every letter and the closing eye are editable geometry.
