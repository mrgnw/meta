package mediadl

import (
	"bytes"
	"errors"
	"os/exec"
	"testing"

	"go.mau.fi/util/ffmpeg"
	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-meta/pkg/messagix/httpclient"
)

func TestTranscodeInstagramWebMAudio(t *testing.T) {
	if !ffmpeg.Supported() || !ffmpeg.ProbeSupported() {
		t.Skip("FFmpeg and ffprobe are required")
	}
	ctx := t.Context()
	raw, err := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=duration=0.1", "-c:a", "opus", "-strict", "experimental",
		"-f", "webm", "pipe:1").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		mimeType string
		waveform *httpclient.WaveformData
	}{
		{"attachment", "audio/webm", nil},
		{"voice_note", "audio/webm;codecs=opus", &httpclient.WaveformData{
			Amplitudes: []float64{0.25, 0.5}, SamplingFrequency: 20,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			media := &httpclient.MercuryUploadMedia{
				Filename: "recording.webm", MimeType: tc.mimeType, MediaData: raw,
				IsVoiceClip: tc.waveform != nil, WaveformData: tc.waveform,
			}
			if err := transcodeInstagramWebMAudio(t.Context(), media); err != nil {
				t.Fatal(err)
			}
			if media.MimeType != "audio/mp4" || media.Filename != "recording.m4a" {
				t.Fatalf("unexpected output metadata: %s %s", media.MimeType, media.Filename)
			}
			if media.IsVoiceClip != (tc.waveform != nil) || media.WaveformData != tc.waveform {
				t.Fatal("voice metadata changed")
			}
			probe := exec.CommandContext(t.Context(), "ffprobe", "-v", "error",
				"-show_entries", "stream=codec_name,codec_type:format=format_name", "-of", "csv=p=0", "pipe:0")
			probe.Stdin = bytes.NewReader(media.MediaData)
			if out, err := probe.Output(); err != nil || string(out) != "aac,audio\n\"mov,mp4,m4a,3gp,3g2,mj2\"\n" {
				t.Fatalf("expected AAC audio in MP4, got %q (%v)", out, err)
			}
		})
	}
}

func TestTranscodeInstagramWebMAudioErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		want error
	}{
		{"invalid_or_no_ffmpeg", []byte("invalid WebM"), bridgev2.ErrMediaConvertFailed},
		{"oversized", make([]byte, MaxInstagramUploadSize+1), bridgev2.ErrMediaTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			media := &httpclient.MercuryUploadMedia{
				Filename: "recording.webm", MimeType: "audio/webm", MediaData: tc.data,
			}
			if err := transcodeInstagramWebMAudio(t.Context(), media); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if media.Filename != "recording.webm" || media.MimeType != "audio/webm" || !bytes.Equal(media.MediaData, tc.data) {
				t.Fatal("media changed after failed conversion")
			}
		})
	}
}
