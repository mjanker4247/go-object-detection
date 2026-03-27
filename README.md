<p align="center">
  <img
    src="./.github/cover.png"
    alt="Golang - Realtime Object Detection"
  />
</p>

> Wallpaper by: Mayderson Mello

# Golang - Realtime Object Detection

## Overview

This project is written in Golang to perform real-time object detection on security cameras, webcams or video files.

Tensorflow was used with a pre-trained model called COCO SSD, to perform the detections in the captured video frame, and with the use of OpenCV it was possible to draw a rectangle in the area where the object was located, and also write a text with the name of the detected object.

- [x] Tensorflow
- [x] OpenCV
- [x] Model COCO SSD
- [x] Concurrency using Goroutines
- [x] Workers

---

## Demo

https://user-images.githubusercontent.com/22561893/232327621-d48de6ee-3f16-446b-820f-b4ba58f1d859.mp4

## Environment

The application runs natively in Go and requires OpenCV and TensorFlow C libraries installed on the host.

- **Linux/macOS:** Install OpenCV (with pkg-config) and the [TensorFlow C library](https://www.tensorflow.org/install/lang_c). See the [gocv install guide](https://github.com/hybridgroup/gocv#installation).
- **Windows:** Install [MSYS2](https://www.msys2.org/) and run `pacman -S mingw-w64-x86_64-opencv` inside MSYS2. Download the TensorFlow C library and extract to `C:\libtensorflow`. Build using `task build:windows` (see [Taskfile.yml](./Taskfile.yml)).

---

## Setup app

### Define cameras

Change the `getCameras` function in the [main.go](./cmd/main.go) file, adding the cameras you want to run object detection. The `Input` attribute must be specified an **RTSP** url of the security camera or the **Device ID** of your Webcam or even a **local video file**.

```go
// List of cameras to run object detection
func getCameras() (cameras []entity.VideoStream) {
	cameras = []entity.VideoStream{
		{
			ID:    "1",
			Label: "Camera 1",
			Input: "rtsp://host:port",
		},
	}

	return cameras
}
```

## Run app

Install dependencies:

```sh
$ go mod tidy
# or
$ task tidy
```

Run the GUI app:

```sh
$ task run
# or
$ go run ./cmd/gui
```

Run the CLI app:

```sh
$ task run:cli
# or
$ go run ./cmd/main.go
```

Build binaries:

```sh
# Linux / macOS
$ task build          # GUI → bin/object-detection-gui
$ task build:cli      # CLI → bin/object-detection

# Windows
$ task build:windows      # GUI → bin/object-detection-gui.exe
$ task build:windows:cli  # CLI → bin/object-detection.exe
```
