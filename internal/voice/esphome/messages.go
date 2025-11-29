package esphome

import (
	"unsafe"

	"google.golang.org/protobuf/encoding/protowire"
)

const (
	MsgHelloRequest                   uint16 = 1
	MsgHelloResponse                  uint16 = 2
	MsgAuthenticationRequest          uint16 = 3
	MsgAuthenticationResponse         uint16 = 4
	MsgDisconnectRequest              uint16 = 5
	MsgDisconnectResponse             uint16 = 6
	MsgPingRequest                    uint16 = 7
	MsgPingResponse                   uint16 = 8
	MsgDeviceInfoRequest              uint16 = 9
	MsgDeviceInfoResponse             uint16 = 10
	MsgListEntitiesRequest            uint16 = 11
	MsgSubscribeStatesRequest         uint16 = 20
	MsgSubscribeVoiceAssistant        uint16 = 89
	MsgVoiceAssistantRequest          uint16 = 90
	MsgVoiceAssistantResponse         uint16 = 91
	MsgVoiceAssistantEventResponse    uint16 = 92
	MsgVoiceAssistantAudio            uint16 = 106
	MsgVoiceAssistantAnnounceRequest  uint16 = 119
	MsgVoiceAssistantAnnounceFinished uint16 = 120
)

const (
	VoiceAssistantError          uint32 = 0
	VoiceAssistantRunStart       uint32 = 1
	VoiceAssistantRunEnd         uint32 = 2
	VoiceAssistantSTTStart       uint32 = 3
	VoiceAssistantSTTEnd         uint32 = 4
	VoiceAssistantIntentStart    uint32 = 5
	VoiceAssistantIntentEnd      uint32 = 6
	VoiceAssistantTTSStart       uint32 = 7
	VoiceAssistantTTSEnd         uint32 = 8
	VoiceAssistantWakeWordStart  uint32 = 9
	VoiceAssistantWakeWordEnd    uint32 = 10
	VoiceAssistantSTTVadStart    uint32 = 11
	VoiceAssistantSTTVadEnd      uint32 = 12
	VoiceAssistantTTSStreamStart uint32 = 13
	VoiceAssistantTTSStreamEnd   uint32 = 14
)

const (
	VoiceAssistantSubscribeFlagAPIAudio uint32 = 1 << 2
)

const (
	FeatureVoiceAssistant    uint32 = 1 << 0
	FeatureSpeaker           uint32 = 1 << 1
	FeatureAPIAudio          uint32 = 1 << 2
	FeatureTimers            uint32 = 1 << 3
	FeatureAnnounce          uint32 = 1 << 4
	FeatureStartConversation uint32 = 1 << 5
)

type HelloRequest struct {
	ClientInfo      string
	APIVersionMajor uint32
	APIVersionMinor uint32
}

func (m *HelloRequest) Encode() []byte {
	var buf []byte
	if m.ClientInfo != "" {
		buf = protowire.AppendTag(buf, 1, protowire.BytesType)
		buf = protowire.AppendString(buf, m.ClientInfo)
	}
	if m.APIVersionMajor != 0 {
		buf = protowire.AppendTag(buf, 2, protowire.VarintType)
		buf = protowire.AppendVarint(buf, uint64(m.APIVersionMajor))
	}
	if m.APIVersionMinor != 0 {
		buf = protowire.AppendTag(buf, 3, protowire.VarintType)
		buf = protowire.AppendVarint(buf, uint64(m.APIVersionMinor))
	}
	return buf
}

type HelloResponse struct {
	APIVersionMajor uint32
	APIVersionMinor uint32
	ServerInfo      string
	Name            string
}

func (m *HelloResponse) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.APIVersionMajor = uint32(v)
				data = data[n:]
			}
		case 2:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.APIVersionMinor = uint32(v)
				data = data[n:]
			}
		case 3:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.ServerInfo = v
				data = data[n:]
			}
		case 4:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Name = v
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

type AuthenticationRequest struct {
	Password string
}

func (m *AuthenticationRequest) Encode() []byte {
	var buf []byte
	buf = protowire.AppendTag(buf, 1, protowire.BytesType)
	buf = protowire.AppendString(buf, m.Password)
	return buf
}

type AuthenticationResponse struct {
	InvalidPassword bool
}

func (m *AuthenticationResponse) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.InvalidPassword = v != 0
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

type DeviceInfoRequest struct{}

func (m *DeviceInfoRequest) Encode() []byte {
	return nil
}

type DeviceInfoResponse struct {
	UsesPassword                bool
	Name                        string
	MacAddress                  string
	EsphomeVersion              string
	CompilationTime             string
	Model                       string
	HasDeepSleep                bool
	ProjectName                 string
	ProjectVersion              string
	WebserverPort               uint32
	LegacyVoiceAssistantVersion uint32
	VoiceAssistantFeatureFlags  uint32
	LegacyBluetoothProxyVersion uint32
	BluetoothProxyFeatureFlags  uint32
	Manufacturer                string
	FriendlyName                string
	SuggestedArea               string
}

func (m *DeviceInfoResponse) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.UsesPassword = v != 0
				data = data[n:]
			}
		case 2:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Name = v
				data = data[n:]
			}
		case 3:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.MacAddress = v
				data = data[n:]
			}
		case 4:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.EsphomeVersion = v
				data = data[n:]
			}
		case 5:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.CompilationTime = v
				data = data[n:]
			}
		case 6:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Model = v
				data = data[n:]
			}
		case 7:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.HasDeepSleep = v != 0
				data = data[n:]
			}
		case 8:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.ProjectName = v
				data = data[n:]
			}
		case 9:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.ProjectVersion = v
				data = data[n:]
			}
		case 10:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.WebserverPort = uint32(v)
				data = data[n:]
			}
		case 11:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.LegacyVoiceAssistantVersion = uint32(v)
				data = data[n:]
			}
		case 14:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.VoiceAssistantFeatureFlags = uint32(v)
				data = data[n:]
			}
		case 12:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.LegacyBluetoothProxyVersion = uint32(v)
				data = data[n:]
			}
		case 15:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.BluetoothProxyFeatureFlags = uint32(v)
				data = data[n:]
			}
		case 13:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Manufacturer = v
				data = data[n:]
			}
		case 16:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.FriendlyName = v
				data = data[n:]
			}
		case 18:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.SuggestedArea = v
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

type SubscribeVoiceAssistantRequest struct {
	Subscribe bool
	Flags     uint32
}

func (m *SubscribeVoiceAssistantRequest) Encode() []byte {
	var buf []byte
	buf = protowire.AppendTag(buf, 1, protowire.VarintType)
	if m.Subscribe {
		buf = protowire.AppendVarint(buf, 1)
	} else {
		buf = protowire.AppendVarint(buf, 0)
	}
	if m.Flags != 0 {
		buf = protowire.AppendTag(buf, 2, protowire.VarintType)
		buf = protowire.AppendVarint(buf, uint64(m.Flags))
	}
	return buf
}

type VoiceAssistantAudioSettings struct {
	NoiseSuppressionLevel uint32
	AutoGain              uint32
	VolumeMultiplier      float32
}

func (m *VoiceAssistantAudioSettings) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.NoiseSuppressionLevel = uint32(v)
				data = data[n:]
			}
		case 2:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.AutoGain = uint32(v)
				data = data[n:]
			}
		case 3:
			if wireType == protowire.Fixed32Type {
				v, n := protowire.ConsumeFixed32(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.VolumeMultiplier = float32FromBits(v)
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

type VoiceAssistantRequest struct {
	Start          bool
	ConversationID string
	Flags          uint32
	AudioSettings  *VoiceAssistantAudioSettings
	WakeWordPhrase string
}

func (m *VoiceAssistantRequest) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Start = v != 0
				data = data[n:]
			}
		case 2:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.ConversationID = v
				data = data[n:]
			}
		case 3:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Flags = uint32(v)
				data = data[n:]
			}
		case 4:
			if wireType == protowire.BytesType {
				msgData, n := protowire.ConsumeBytes(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.AudioSettings = &VoiceAssistantAudioSettings{}
				if err := m.AudioSettings.Decode(msgData); err != nil {
					return err
				}
				data = data[n:]
			}
		case 5:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeString(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.WakeWordPhrase = v
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

type VoiceAssistantResponse struct {
	Port  uint32
	Error bool
}

func (m *VoiceAssistantResponse) Encode() []byte {
	var buf []byte
	if m.Port != 0 {
		buf = protowire.AppendTag(buf, 1, protowire.VarintType)
		buf = protowire.AppendVarint(buf, uint64(m.Port))
	}
	if m.Error {
		buf = protowire.AppendTag(buf, 2, protowire.VarintType)
		buf = protowire.AppendVarint(buf, 1)
	}
	return buf
}

type VoiceAssistantEventData struct {
	Name  string
	Value string
}

func (m *VoiceAssistantEventData) Encode() []byte {
	var buf []byte
	if m.Name != "" {
		buf = protowire.AppendTag(buf, 1, protowire.BytesType)
		buf = protowire.AppendString(buf, m.Name)
	}
	if m.Value != "" {
		buf = protowire.AppendTag(buf, 2, protowire.BytesType)
		buf = protowire.AppendString(buf, m.Value)
	}
	return buf
}

type VoiceAssistantEventResponse struct {
	EventType uint32
	Data      []VoiceAssistantEventData
}

func (m *VoiceAssistantEventResponse) Encode() []byte {
	var buf []byte
	buf = protowire.AppendTag(buf, 1, protowire.VarintType)
	buf = protowire.AppendVarint(buf, uint64(m.EventType))
	for _, d := range m.Data {
		buf = protowire.AppendTag(buf, 2, protowire.BytesType)
		buf = protowire.AppendBytes(buf, d.Encode())
	}
	return buf
}

type VoiceAssistantAudio struct {
	Data []byte
	End  bool
}

func (m *VoiceAssistantAudio) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.BytesType {
				v, n := protowire.ConsumeBytes(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Data = v
				data = data[n:]
			}
		case 2:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.End = v != 0
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

func (m *VoiceAssistantAudio) Encode() []byte {
	var buf []byte
	if len(m.Data) > 0 {
		buf = protowire.AppendTag(buf, 1, protowire.BytesType)
		buf = protowire.AppendBytes(buf, m.Data)
	}
	if m.End {
		buf = protowire.AppendTag(buf, 2, protowire.VarintType)
		buf = protowire.AppendVarint(buf, 1)
	}
	return buf
}

type PingRequest struct{}

func (m *PingRequest) Encode() []byte {
	return nil
}

type PingResponse struct{}

func (m *PingResponse) Decode(data []byte) error {
	return nil
}

type VoiceAssistantAnnounceRequest struct {
	MediaID            string
	Text               string
	PreannounceMediaID string
	StartConversation  bool
}

func (m *VoiceAssistantAnnounceRequest) Encode() []byte {
	var buf []byte
	if m.MediaID != "" {
		buf = protowire.AppendTag(buf, 1, protowire.BytesType)
		buf = protowire.AppendString(buf, m.MediaID)
	}
	if m.Text != "" {
		buf = protowire.AppendTag(buf, 2, protowire.BytesType)
		buf = protowire.AppendString(buf, m.Text)
	}
	if m.PreannounceMediaID != "" {
		buf = protowire.AppendTag(buf, 3, protowire.BytesType)
		buf = protowire.AppendString(buf, m.PreannounceMediaID)
	}
	if m.StartConversation {
		buf = protowire.AppendTag(buf, 4, protowire.VarintType)
		buf = protowire.AppendVarint(buf, 1)
	}
	return buf
}

type VoiceAssistantAnnounceFinished struct {
	Success bool
}

func (m *VoiceAssistantAnnounceFinished) Decode(data []byte) error {
	for len(data) > 0 {
		fieldNum, wireType, n := protowire.ConsumeTag(data)
		if n < 0 {
			return protowire.ParseError(n)
		}
		data = data[n:]

		switch fieldNum {
		case 1:
			if wireType == protowire.VarintType {
				v, n := protowire.ConsumeVarint(data)
				if n < 0 {
					return protowire.ParseError(n)
				}
				m.Success = v != 0
				data = data[n:]
			}
		default:
			n := protowire.ConsumeFieldValue(fieldNum, wireType, data)
			if n < 0 {
				return protowire.ParseError(n)
			}
			data = data[n:]
		}
	}
	return nil
}

func float32FromBits(bits uint32) float32 {
	return *(*float32)(unsafe.Pointer(&bits))
}
