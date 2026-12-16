package claudecli

import "bytes"

const maxCapturedStderrBytes = 64 * 1024

type limitedBuffer struct {
	buffer bytes.Buffer
}

func (limited *limitedBuffer) Write(chunk []byte) (int, error) {
	remaining := maxCapturedStderrBytes - limited.buffer.Len()
	if remaining > 0 {
		limited.buffer.Write(chunk[:min(remaining, len(chunk))])
	}
	return len(chunk), nil
}

func (limited *limitedBuffer) String() string {
	return limited.buffer.String()
}
