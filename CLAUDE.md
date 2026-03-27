# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Real-time object detection system in Go that processes video streams (RTSP cameras, webcams, video files) using TensorFlow (COCO SSD MobileNet V1) and OpenCV. Detections are drawn as bounding boxes with labels and confidence scores.

## Development Commands

Use [Task](https://taskfile.dev/) (go-task) or plain Go tooling:

```bash
task tidy          # go mod tidy
task run           # run the GUI app
task run:cli       # run the CLI app
task build         # build GUI binary → bin/object-detection-gui
task build:cli     # build CLI binary → bin/object-detection
```

**Windows builds** (requires MSYS2 + libtensorflow — see README):
```bash
task build:windows       # build GUI → bin/object-detection-gui.exe
task build:windows:cli   # build CLI → bin/object-detection.exe
```

**Plain Go:**
```bash
go mod tidy
go run ./cmd/gui      # GUI app
go run ./cmd/main.go  # CLI app
go build ./...
```

## Native Prerequisites

TensorFlow and OpenCV must be installed on the host:

- **Linux/macOS:** Install OpenCV (with pkg-config) and the TensorFlow C library. See the [gocv install guide](https://github.com/hybridgroup/gocv#installation) and [TF C lib](https://www.tensorflow.org/install/lang_c).
- **Windows:** Install [MSYS2](https://www.msys2.org/), then run `pacman -S mingw-w64-x86_64-opencv` inside MSYS2. Download the [TensorFlow C library](https://www.tensorflow.org/install/lang_c) and extract to `C:\libtensorflow`. Override `MSYS2_ROOT`, `TF_ROOT`, and `OPENCV_VERSION` vars in `Taskfile.yml` if your paths differ.

## Architecture

Clean Architecture pattern with three layers:

```
cmd/main.go                              # Entry point: loads model, creates goroutine workers per camera
internal/domain/entity/video-stream.go  # Domain entity: ID, label, input source
internal/usecase/run-detection.go       # Core use case: frame → BMP → TF inference → draw detections
internal/infra/opencv/opencv.go         # OpenCV adapter: capture, encode, draw, display
internal/infra/tensorflow/tensorflow.go # TF adapter: load model, create tensors, run inference
data/models/ssd_mobilenet_v1_coco_*/    # Pre-trained COCO SSD model files
```

**Data flow per frame:**
1. `main.go` spawns one goroutine per camera (`sync.WaitGroup`)
2. OpenCV captures a frame from the video source
3. `RunDetectionUseCase.Execute()` encodes the frame as BMP, creates a TF tensor, runs inference
4. Results filtered at 50% confidence threshold
5. Detected objects get a green rectangle (R:64, G:255, B:134) and label drawn on the frame
6. Frame displayed in an OpenCV window (Linux/X11 only) and detections printed to stdout

## Key Configuration Points

**Adding cameras** — edit `getCameras()` in `cmd/main.go`. The `Input` field accepts:
- Webcam device ID (integer as string): `"0"`
- RTSP URL: `"rtsp://host:port/path"`
- Video file path: `"/path/to/video.mp4"`

**Confidence threshold** — hardcoded at `0.5` in `internal/usecase/run-detection.go`

**Model path** — hardcoded in `cmd/main.go`: `data/models/ssd_mobilenet_v1_coco_2018_01_28/saved_model`

## Dependencies

- `gocv.io/x/gocv` — OpenCV Go bindings (requires OpenCV compiled from source; done in Dockerfile)
- `github.com/wamuir/graft` — TensorFlow Go bindings (requires TF CPU 2.11.0 shared libs; installed in Dockerfile)
- TF session is documented as thread-safe; workers share one session

## Platform Notes

The `Dockerfile` compiles OpenCV from source and installs TensorFlow CPU 2.11.0 shared libraries. Local development outside Docker requires these same native libraries. The container runs as `appuser` (non-root with sudo) with `/dev/video0` mapped for webcam access.
