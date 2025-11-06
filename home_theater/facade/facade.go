package facade

import (
	"lab09/audio"
	"lab09/lighting"
	"lab09/video"
)

type HomeTheaterFacade struct {
	audio    *audio.AudioSystem
	video    *video.VideoProjector
	lighting *lighting.LightingSystem
}

func NewHomeTheaterFacade() *HomeTheaterFacade {
	return &HomeTheaterFacade{
		audio:    &audio.AudioSystem{},
		video:    &video.VideoProjector{},
		lighting: &lighting.LightingSystem{},
	}
}

func (h *HomeTheaterFacade) WatchMovie() []string {
	var log []string
	log = append(log, h.lighting.Dim(2))
	log = append(log, h.video.TurnOn())
	log = append(log, h.video.Focus())
	log = append(log, h.audio.TurnOn())
	log = append(log, h.audio.SetVolume(5))
	return log
}

func (h *HomeTheaterFacade) EndMovie() []string {
	var log []string
	log = append(log, h.audio.TurnOff())
	log = append(log, h.video.TurnOff())
	log = append(log, h.lighting.TurnOff())
	return log
}
