package voice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Config struct {
	WhisperPath string
	ModelPath   string
	Language    string
	Threads     int
}

type Segment struct {
	Start int64
	End   int64
	Text  string
}

type Result struct {
	Text     string
	Language string
	Duration float64
	Segments []Segment
}

type Transcriber struct {
	cfg Config
}

func NewTranscriber(cfg Config) *Transcriber {
	if cfg.Threads == 0 {
		cfg.Threads = 4
	}
	if cfg.Language == "" {
		cfg.Language = "auto"
	}
	return &Transcriber{cfg: cfg}
}

// Transcribe принимает путь к WAV 16kHz mono
func (t *Transcriber) Transcribe(audioPath string) (*Result, error) {
	if _, err := os.Stat(audioPath); err != nil {
		return nil, fmt.Errorf("аудиофайл не найден: %w", err)
	}
	if _, err := os.Stat(t.cfg.WhisperPath); err != nil {
		return nil, fmt.Errorf("whisper-cli не найден: %w", err)
	}
	if _, err := os.Stat(t.cfg.ModelPath); err != nil {
		return nil, fmt.Errorf("модель не найдена: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "whisper-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	outBase := filepath.Join(tmpDir, "out")

	args := []string{
		"-m", t.cfg.ModelPath,
		"-f", audioPath,
		"-l", t.cfg.Language,
		"-t", fmt.Sprintf("%d", t.cfg.Threads),
		"-oj",
		"-of", outBase,
		"-np",
	}

	cmd := exec.Command(t.cfg.WhisperPath, args...)
	cmd.Dir = filepath.Dir(t.cfg.WhisperPath)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("whisper-cli: %w\nstderr: %s", err, stderr.String())
	}

	data, err := os.ReadFile(outBase + ".json")
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать JSON: %w", err)
	}

	var raw struct {
		Result struct {
			Language string `json:"language"`
		} `json:"result"`
		Transcription []struct {
			Offsets struct {
				From int64 `json:"from"`
				To   int64 `json:"to"`
			} `json:"offsets"`
			Text string `json:"text"`
		} `json:"transcription"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	res := &Result{Language: raw.Result.Language}
	var texts []string
	for _, seg := range raw.Transcription {
		txt := strings.TrimSpace(seg.Text)
		res.Segments = append(res.Segments, Segment{
			Start: seg.Offsets.From,
			End:   seg.Offsets.To,
			Text:  txt,
		})
		texts = append(texts, txt)
	}
	res.Text = strings.Join(texts, " ")
	if len(res.Segments) > 0 {
		res.Duration = float64(res.Segments[len(res.Segments)-1].End) / 1000.0
	}
	return res, nil
}

func ConvertToWAV16k(input, output string) error {
	cmd := exec.Command("ffmpeg",
		"-y", "-i", input,
		"-ar", "16000", "-ac", "1",
		"-c:a", "pcm_s16le", output,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg: %w\n%s", err, stderr.String())
	}
	return nil
}
