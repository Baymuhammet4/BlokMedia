package v0

import service_interface "blok/internal/service/interface"

type videoController struct {
	videoUC service_interface.VideoUseCase
}

func NewVideoController(videoUC service_interface.VideoUseCase) *videoController {
	return &videoController{videoUC: videoUC}
}
