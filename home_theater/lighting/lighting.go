package lighting

type LightingSystem struct{}

func (l *LightingSystem) Dim(level int) string {
	return "The lights are dimmed to " + string(rune('0'+level)) + "0%"
}

func (l *LightingSystem) TurnOff() string {
	return "Light is off"
}
