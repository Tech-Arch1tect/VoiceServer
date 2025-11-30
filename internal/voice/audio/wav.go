package audio

import (
	"encoding/binary"
	"fmt"
)

type WAVHeader struct {
	SampleRate    uint32
	NumChannels   uint16
	BitsPerSample uint16
	DataSize      uint32
}

func ParseWAV(wavData []byte) ([]byte, *WAVHeader, error) {
	if len(wavData) < 44 {
		return nil, nil, fmt.Errorf("WAV data too short")
	}

	if string(wavData[0:4]) != "RIFF" || string(wavData[8:12]) != "WAVE" {
		return nil, nil, fmt.Errorf("invalid WAV format")
	}

	offset := 12
	var header WAVHeader

	for offset < len(wavData)-8 {
		chunkID := string(wavData[offset : offset+4])
		chunkSize := binary.LittleEndian.Uint32(wavData[offset+4 : offset+8])

		if chunkID == "fmt " {
			if chunkSize < 16 {
				return nil, nil, fmt.Errorf("fmt chunk too small")
			}
			header.NumChannels = binary.LittleEndian.Uint16(wavData[offset+10 : offset+12])
			header.SampleRate = binary.LittleEndian.Uint32(wavData[offset+12 : offset+16])
			header.BitsPerSample = binary.LittleEndian.Uint16(wavData[offset+22 : offset+24])
		} else if chunkID == "data" {
			header.DataSize = chunkSize
			dataStart := offset + 8
			dataEnd := dataStart + int(chunkSize)
			if dataEnd > len(wavData) {
				dataEnd = len(wavData)
			}
			return wavData[dataStart:dataEnd], &header, nil
		}

		offset += 8 + int(chunkSize)
		if chunkSize%2 != 0 {
			offset++
		}
	}

	return nil, nil, fmt.Errorf("data chunk not found")
}
