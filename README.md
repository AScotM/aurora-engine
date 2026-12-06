# Aurora Engine 2.0

A Linux terminal bioluminescence simulation in Go, using only the standard library. The default animation fits the terminal at startup, leaving a margin to prevent scrolling. A dark procedural landscape supports a broad field of softly glowing fireflies.

## Build and run

```sh
go build -o aurora main.go
./aurora
./aurora -scene river -palette moon
./aurora -scene grove -palette forest -fps 12 -fireflies 300
./aurora -auto-size=false -width 180 -height 80
```

Height is measured in pixel rows; two rows occupy one terminal character row. Ctrl+C exits. Resize the terminal before starting; live resize is not implemented. Default rendering is 15 FPS. Explicit dimensions override automatic sizing. The canvas is limited to 400 by 200 pixels.

## Exports

```sh
./aurora -duration 10 -width 180 -height 80 -seed 42 -snapshot scene.png -metrics metrics.json -timeline timeline.csv
```

Positive duration selects offline simulation, not real-time animation. PNG and PPM snapshots are supported. Timeline CSV records sampled statistics. The existing JSON configuration is supported with explicit CLI flags taking precedence.

## Architecture

Spatial buckets index previous-step particle positions. Local phase coupling uses the previous state to avoid update-order bias. Simulation substeps limit integration intervals to 1/30 second. A radial lookup table replaces per-pixel exponential glow calculations; static scenery is precomputed. ANSI color quantization and repeated-color suppression reduce terminal traffic. Frame rate is capped by a ticker, not a busy loop. CPU load depends on canvas size, population and terminal emulator.

The legacy archive and analytical helpers remain in source; full checkpoint/resume and advanced flow-field integration are not exposed by this release. The simulation uses bounded substeps rather than a single invariant timestep across all FPS settings.

## Tests

```sh
go test main.go main_test.go
```

GPL-3.0. See LICENSE.
