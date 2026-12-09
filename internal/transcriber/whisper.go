//go:build !nocgo

package transcriber

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"

	wav "github.com/go-audio/wav"
	whisper "github.com/ggerganov/whisper.cpp/bindings/go"
)

// Transcribe runs whisper inference on a 16kHz mono WAV file.
func Transcribe(modelPath, wavPath, lang string, verbose bool) ([]Segment, error) {
	samples, err := loadWAVSamples(wavPath)
	if err != nil {
		return nil, fmt.Errorf("load wav: %w", err)
	}

	restore := suppressFd2If(!verbose)
	ctx := whisper.Whisper_init(modelPath)
	restore()

	if ctx == nil {
		return nil, fmt.Errorf("failed to load model: %s", modelPath)
	}
	defer func() {
		// Freeing the model prints "ggml_metal_free: deallocating" to
		// stderr, which would break the progress line.
		restore := suppressFd2If(!verbose)
		ctx.Whisper_free()
		restore()
	}()

	params := ctx.Whisper_full_default_params(whisper.SAMPLING_GREEDY)
	params.SetThreads(runtime.NumCPU())
	params.SetTranslate(false)
	params.SetPrintProgress(false)
	params.SetPrintRealtime(false)
	params.SetPrintTimestamps(false)
	params.SetPrintSpecial(false)

	if lang != "auto" && lang != "" {
		langID := ctx.Whisper_lang_id(lang)
		if langID < 0 {
			return nil, fmt.Errorf("unknown language: %s", lang)
		}
		if err := params.SetLanguage(langID); err != nil {
			return nil, fmt.Errorf("set language: %w", err)
		}
	}

	var progress func(int)
	if verbose {
		progress = func(p int) {
			fmt.Fprintf(os.Stderr, "\r[whisper] transcribing... %d%%", p)
		}
	}

	restore = suppressFd2If(!verbose)
	err = ctx.Whisper_full(params, samples, nil, nil, progress)
	restore()

	if verbose {
		fmt.Fprintf(os.Stderr, "\r[whisper] transcription complete.   \n")
	}

	if err != nil {
		return nil, fmt.Errorf("whisper_full: %w", err)
	}

	n := ctx.Whisper_full_n_segments()
	segments := make([]Segment, 0, n)
	for i := 0; i < n; i++ {
		text := strings.TrimSpace(ctx.Whisper_full_get_segment_text(i))
		if text == "" {
			continue
		}
		// whisper timestamps are in 10ms units
		t0 := ctx.Whisper_full_get_segment_t0(i) * 10
		t1 := ctx.Whisper_full_get_segment_t1(i) * 10
		segments = append(segments, Segment{
			StartMs: t0,
			EndMs:   t1,
			Text:    text,
		})
	}
	return segments, nil
}

func suppressFd2If(cond bool) func() {
	if !cond {
		return func() {}
	}
	devNull, err := syscall.Open(os.DevNull, syscall.O_WRONLY, 0)
	if err != nil {
		return func() {}
	}
	saved, err := syscall.Dup(2)
	if err != nil {
		syscall.Close(devNull)
		return func() {}
	}
	if err := syscall.Dup2(devNull, 2); err != nil {
		syscall.Close(devNull)
		syscall.Close(saved)
		return func() {}
	}
	syscall.Close(devNull)
	return func() {
		syscall.Dup2(saved, 2)
		syscall.Close(saved)
	}
}

func loadWAVSamples(path string) ([]float32, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := wav.NewDecoder(f)
	buf, err := dec.FullPCMBuffer()
	if err != nil {
		return nil, fmt.Errorf("decode wav: %w", err)
	}
	return buf.AsFloat32Buffer().Data, nil
}
