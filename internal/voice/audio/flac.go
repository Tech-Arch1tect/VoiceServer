package audio

import (
	"bytes"
	"fmt"

	"github.com/mewkiz/flac"
	"github.com/mewkiz/flac/frame"
	"github.com/mewkiz/flac/meta"
)

const (
	flacBitsPerSample = 16
	flacChannels      = 1
	flacBlockSize     = 4096
)

func EncodeToFLAC(wavData []byte) ([]byte, error) {
	pcmData, header, err := ParseWAV(wavData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse WAV: %w", err)
	}

	samples := pcmToFloat64(pcmData)
	return samplesToFLAC(samples, int(header.SampleRate))
}

func pcmToFloat64(pcmData []byte) []float64 {
	numSamples := len(pcmData) / 2
	samples := make([]float64, numSamples)

	for i := 0; i < numSamples; i++ {
		sample := int16(pcmData[i*2]) | int16(pcmData[i*2+1])<<8
		samples[i] = float64(sample) / 32768.0
	}

	return samples
}

func samplesToFLAC(samples []float64, rate int) ([]byte, error) {
	buf := new(bytes.Buffer)

	info := &meta.StreamInfo{
		BlockSizeMin:  flacBlockSize,
		BlockSizeMax:  flacBlockSize,
		SampleRate:    uint32(rate),
		NChannels:     flacChannels,
		BitsPerSample: flacBitsPerSample,
		NSamples:      uint64(len(samples)),
	}

	enc, err := flac.NewEncoder(buf, info)
	if err != nil {
		return nil, fmt.Errorf("failed to create encoder: %w", err)
	}

	for offset := 0; offset < len(samples); offset += flacBlockSize {
		end := offset + flacBlockSize
		if end > len(samples) {
			end = len(samples)
		}

		block := samples[offset:end]
		subframeSamples := make([]int32, len(block))
		for i, s := range block {
			sample := int32(s * 32767)
			if sample > 32767 {
				sample = 32767
			} else if sample < -32768 {
				sample = -32768
			}
			subframeSamples[i] = sample
		}

		f := &frame.Frame{
			Header: frame.Header{
				BlockSize:     uint16(len(block)),
				SampleRate:    uint32(rate),
				Channels:      frame.ChannelsMono,
				BitsPerSample: flacBitsPerSample,
			},
			Subframes: []*frame.Subframe{
				{
					SubHeader: frame.SubHeader{
						Pred: frame.PredVerbatim,
					},
					Samples:  subframeSamples,
					NSamples: len(block),
				},
			},
		}

		if err := enc.WriteFrame(f); err != nil {
			return nil, fmt.Errorf("failed to write frame: %w", err)
		}
	}

	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("failed to close encoder: %w", err)
	}

	return buf.Bytes(), nil
}
