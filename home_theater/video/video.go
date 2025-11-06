package video

type VideoProjector struct{}

func (v *VideoProjector) TurnOn() string {
	return "Projector turn on"
}

func (v *VideoProjector) Focus() string {
	return "Projector focused"
}

func (v *VideoProjector) TurnOff() string {
	return "Projector turn off"
}
