# Intermezzo

A 24-second first-person short. A performer puts on a mask and stops mid-gesture. You lift the mask away and put it on. The room passes through several representations of the same pose before coming apart along its own triangle edges.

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
./render.sh proof 640 0 35 72 107 151 180 201 211 221 234 255 263 279 288 298 309 334 358 388 430 480 570
./render.sh frames 1280 all
./package.sh frames intermezzo.mp4
```

Use fresh output directories. The script builds a temporary Go module with a local replacement for the SDK and disables module downloads. The output includes the three editable Blueprint kits, their compiled GLBs and the requested PNGs. Each kit is a library of parts in local coordinates. To see them assembled and animated, render a frame. The Go timeline places the reloaded geometry in native animation scenes. There is no single baked GLB clip for the film.

Frames run from 0000 to 0575 inclusive at 24 fps. The script reuses identical held exposures. For a local test, pass a width divisible by 16 and a list of frame numbers instead of `all`. Use 1280 for final comparisons.

## Scene guide

| Source | What to edit |
| --- | --- |
| `blueprint.go` | Native Direct Blueprint shapes, paired mask apertures, profile rings, face and wall textures, materials, tessellation levels |
| `performance.go` | Stage, hinged and articulated forms, camera, hands, mask transfer and the interrupted gesture |
| `representations.go` | Exposure holds, changes of representation, native voxel sampling and triangle breakup |
| `carnival.go` | White set, deterministic fireworks, fish, bubbles, eye-flower and the closing word |
| `main.go` | Blueprint build and reload, scene evaluation, CPU rendering, PNG sequence |

## Exposure sheet

| Frames | Treatment |
| --- | --- |
| 0–210 | First-person performance in the regular renderer. The mask reaches the lens and occludes it. |
| 211–220 | The unmasked performer remains frozen across the table. Camera and pose are locked for the comparisons. |
| 221–233 | Native voxel geometry from the LOD 2 performer at resolution 41. The room and table remain the original geometry to keep the grid concentrated on the figure. |
| 234–246 | Native low-poly reduction and paint baking on the full scene. |
| 247–278 | Authored LOD 0, 1, 2, then 1 in regular shading. The held scene contains 11,108, 4,744 and 1,892 drawn triangles respectively. The levels change profile tessellation, folds and small parts. These are authored changes, separate from the renderer styles. |
| 279–308 | Native ink, pixel art and papercraft in succession. Papercraft changes geometry. Fine facial paint is intentionally lost in some representations. |
| 309–324 | Native wireframe on LOD 1. |
| 325–357 | The same posed triangle panels separate, spin and shrink in world space. The native wireframe renderer draws their moving edges. |
| 358–366 | White room. |
| 367–575 | Fireworks, the crowned fish and its bubbles, a blinking flower, and a word built from solid shapes. |

The scene uses a sampled Go timeline with explicit poses, without external motion capture or a physics engine. Finger contacts are staged visually. The voxel pass deliberately trades fine detail for large blocks. The title and the rest of the animation are editable geometry.
