package api

import (
	"github.com/whiterage/MazeGo/internal/domain/model"
	"github.com/whiterage/MazeGo/internal/generator"
	"github.com/whiterage/MazeGo/internal/loader"
	"github.com/whiterage/MazeGo/internal/solver"

	"github.com/gin-gonic/gin"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) LoadMaze(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer src.Close()

	maze, err := loader.LoaderFromReader(src)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, MazeResponse{
		Rows:   maze.Rows,
		Cols:   maze.Cols,
		Right:  maze.Right,
		Bottom: maze.Bottom,
	})
}

func (h *Handler) Generate(c *gin.Context) {
	var req struct {
		Rows int `json:"rows"`
		Cols int `json:"cols"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	gen, err := generator.Generate(req.Rows, req.Cols)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, MazeResponse{
		Rows:   gen.Rows,
		Cols:   gen.Cols,
		Right:  gen.Right,
		Bottom: gen.Bottom,
	})
}

func (h *Handler) Solve(c *gin.Context) {
	var req struct {
		Maze  MazeResponse `json:"maze"`
		Start solver.Point `json:"start"`
		End   solver.Point `json:"end"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	maze := model.Maze{
		Rows:   req.Maze.Rows,
		Cols:   req.Maze.Cols,
		Right:  req.Maze.Right,
		Bottom: req.Maze.Bottom,
	}

	solve, ok := solver.FindByBFS(&maze, req.Start, req.End)
	if !ok {
		c.JSON(400, gin.H{"error": "not found"})
		return
	}

	c.JSON(200, SolveResponse{Path: solve})
}
