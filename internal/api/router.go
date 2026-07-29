package api

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine) {
	h := NewHandler()

	r.Static("/", "./web")

	api := r.Group("/api")
	{
		api.POST("/maze/load", h.LoadMaze)
		api.POST("/maze/generate", h.Generate)
		api.POST("/maze/solve", h.Solve)
	}
}
