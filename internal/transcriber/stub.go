//go:build nocgo

package transcriber

import "errors"

// Transcribe is a stub used in CI/test builds without whisper.cpp CGo dependencies.
func Transcribe(modelPath, wavPath, lang string, verbose bool) ([]Segment, error) {
	return nil, errors.New("whisper not available: build without -tags nocgo for real transcription")
}

// Close is a no-op in builds without whisper.
func Close() {}
