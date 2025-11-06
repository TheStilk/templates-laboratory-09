package audio

type AudioSystem struct{}

func (a *AudioSystem) TurnOn() string {
	return "Audio system on"
}

func (a *AudioSystem) SetVolume(level int) string {
	return "Volume increased to " + string(rune('0'+level))
}

func (a *AudioSystem) TurnOff() string {
	return "Audio system off"
}
