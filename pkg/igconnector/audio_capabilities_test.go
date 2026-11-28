package igconnector

import (
	"testing"

	"go.mau.fi/util/ffmpeg"
	"maunium.net/go/mautrix/event"
)

func TestWebMAudioCapability(t *testing.T) {
	expected := event.CapLevelRejected
	if ffmpeg.Supported() {
		expected = event.CapLevelPartialSupport
	}
	for _, kind := range []event.CapabilityMsgType{event.MsgAudio, event.CapMsgVoice} {
		if support := igCaps.File[kind].GetMimeSupport("audio/webm;codecs=opus"); support != expected {
			t.Errorf("%s: WebM support = %v, want %v", kind, support, expected)
		}
	}
}
