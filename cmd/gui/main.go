package main

import (
	"context"
	"image"
	"log"
	"path/filepath"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"gocv.io/x/gocv"

	"github.com/Sup3r-Us3r/go-object-detection/internal/infra/opencv"
	"github.com/Sup3r-Us3r/go-object-detection/internal/infra/tensorflow"
	"github.com/Sup3r-Us3r/go-object-detection/internal/usecase"
)

type detectionApp struct {
	fyneApp fyne.App
	window  fyne.Window

	openCV              *opencv.OpenCVImageProcessor
	runDetectionUseCase *usecase.RunDetectionUseCase

	mu         sync.Mutex
	cancelFunc context.CancelFunc
	running    bool

	// UI
	videoImage   *canvas.Image
	startBtn     *widget.Button
	stopBtn      *widget.Button
	sourceSelect *widget.Select
	urlEntry     *widget.Entry
	browseBtn    *widget.Button
	statusLabel  *widget.Label
	toggleBtn    *widget.Button
	split        *container.Split
	collapsed    bool
}

func main() {
	tfML := tensorflow.NewTensorflowMachineLearning()
	openCV := opencv.NewOpenCVImageProcessor()

	modelPath, err := filepath.Abs("data/models/ssd_mobilenet_v1_coco_2018_01_28/saved_model")
	if err != nil {
		log.Fatal(err)
	}

	model, tfSession, err := tfML.LoadSavedModel(modelPath)
	if err != nil {
		log.Fatal(err)
	}
	defer model.Session.Close()
	defer tfSession.Close()

	a := &detectionApp{
		fyneApp:             app.New(),
		openCV:              openCV,
		runDetectionUseCase: usecase.NewRunDetectionUseCase(tfML, openCV),
	}
	a.start()
}

func (a *detectionApp) start() {
	a.window = a.fyneApp.NewWindow("Go Object Detection")
	a.window.Resize(fyne.NewSize(1280, 720))
	a.window.SetContent(a.buildUI())
	a.window.ShowAndRun()
}

func (a *detectionApp) buildUI() fyne.CanvasObject {
	// --- Video canvas ---
	blank := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	a.videoImage = canvas.NewImageFromImage(blank)
	a.videoImage.FillMode = canvas.ImageFillContain
	a.videoImage.SetMinSize(fyne.NewSize(640, 480))
	videoArea := container.NewMax(a.videoImage)

	// --- Source selector ---
	a.urlEntry = widget.NewEntry()
	a.urlEntry.SetPlaceHolder("rtsp://host:port/stream or /path/to/file.mp4")
	a.urlEntry.Hide()

	a.browseBtn = widget.NewButtonWithIcon("Browse file…", theme.FolderOpenIcon(), a.browseFile)
	a.browseBtn.Hide()

	a.sourceSelect = widget.NewSelect(
		[]string{"Webcam 0", "Webcam 1", "RTSP URL", "Video File"},
		func(s string) {
			switch s {
			case "Webcam 0", "Webcam 1":
				a.urlEntry.Hide()
				a.browseBtn.Hide()
			case "RTSP URL":
				a.urlEntry.SetPlaceHolder("rtsp://host:port/stream")
				a.urlEntry.Show()
				a.browseBtn.Hide()
			case "Video File":
				a.urlEntry.SetPlaceHolder("/path/to/video.mp4")
				a.urlEntry.Show()
				a.browseBtn.Show()
			}
		},
	)
	a.sourceSelect.SetSelected("Webcam 0")

	// --- Start / Stop ---
	a.startBtn = widget.NewButtonWithIcon("Start", theme.MediaPlayIcon(), a.startStream)
	a.startBtn.Importance = widget.HighImportance

	a.stopBtn = widget.NewButtonWithIcon("Stop", theme.MediaStopIcon(), a.stopStream)
	a.stopBtn.Disable()

	// --- Status ---
	a.statusLabel = widget.NewLabel("Ready")
	a.statusLabel.Wrapping = fyne.TextWrapWord

	// --- Sidebar layout ---
	sidebar := container.NewVBox(
		widget.NewLabelWithStyle("Object Detection", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		widget.NewLabel("Video Source"),
		a.sourceSelect,
		a.urlEntry,
		a.browseBtn,
		widget.NewSeparator(),
		container.NewGridWithColumns(2, a.startBtn, a.stopBtn),
		widget.NewSeparator(),
		a.statusLabel,
	)
	sidebarContainer := container.NewPadded(sidebar)

	// --- Collapsible split ---
	a.split = container.NewHSplit(sidebarContainer, videoArea)
	a.split.Offset = 0.22

	// --- Toggle button always visible at top-left ---
	a.toggleBtn = widget.NewButtonWithIcon("", theme.MenuIcon(), a.toggleSidebar)
	topBar := container.NewHBox(a.toggleBtn, layout.NewSpacer())

	return container.NewBorder(topBar, nil, nil, nil, a.split)
}

func (a *detectionApp) toggleSidebar() {
	a.collapsed = !a.collapsed
	if a.collapsed {
		a.split.SetOffset(0)
	} else {
		a.split.SetOffset(0.22)
	}
}

func (a *detectionApp) browseFile() {
	dialog.ShowFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		defer r.Close()
		a.urlEntry.SetText(r.URI().Path())
	}, a.window)
}

func (a *detectionApp) inputSource() interface{} {
	switch a.sourceSelect.Selected {
	case "Webcam 0":
		return 0
	case "Webcam 1":
		return 1
	default:
		return a.urlEntry.Text
	}
}

func (a *detectionApp) startStream() {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return
	}
	a.running = true
	a.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	a.cancelFunc = cancel

	a.startBtn.Disable()
	a.stopBtn.Enable()
	a.statusLabel.SetText("Connecting…")

	input := a.inputSource()

	go func() {
		a.statusLabel.SetText("Running")

		err := a.openCV.CaptureStreamVideoWithContext(ctx, input, func(frame gocv.Mat) {
			a.runDetectionUseCase.Execute(frame)
			img := matToRGBA(frame)
			a.videoImage.Image = img
			canvas.Refresh(a.videoImage)
		})

		a.mu.Lock()
		a.running = false
		a.mu.Unlock()

		a.startBtn.Enable()
		a.stopBtn.Disable()

		if err != nil && ctx.Err() == nil {
			a.statusLabel.SetText("Error: " + err.Error())
		} else {
			a.statusLabel.SetText("Stopped")
		}
	}()
}

func (a *detectionApp) stopStream() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancelFunc != nil {
		a.cancelFunc()
	}
}

// matToRGBA converts a BGR gocv.Mat to *image.RGBA for display in Fyne.
func matToRGBA(mat gocv.Mat) *image.RGBA {
	rgba := gocv.NewMat()
	defer rgba.Close()
	gocv.CvtColor(mat, &rgba, gocv.ColorBGRToRGBA)
	img := image.NewRGBA(image.Rect(0, 0, mat.Cols(), mat.Rows()))
	copy(img.Pix, rgba.ToBytes())
	return img
}
