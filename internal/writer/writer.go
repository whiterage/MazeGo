package writer

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/whiterage/MazeGo/internal/domain/model"
	"io"
	"os"
)

func Save(path string, maze *model.Maze) error {
	if maze == nil {
		return errors.New("maze is nil")
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return Write(file, maze)
}

func Write(output io.Writer, maze *model.Maze) error {
	if maze == nil {
		return errors.New("maze is nil")
	}

	writer := bufio.NewWriter(output)
	if _, err := fmt.Fprintf(writer, "%d %d\n", maze.Rows, maze.Cols); err != nil {
		return err
	}

	if err := writeMatrix(writer, maze.Right); err != nil {
		return err
	}

	if _, err := writer.WriteString("\n"); err != nil {
		return err
	}

	if err := writeMatrix(writer, maze.Bottom); err != nil {
		return err
	}

	return writer.Flush()
}

func writeMatrix(writer *bufio.Writer, matrix [][]int) error {
	for _, row := range matrix {
		for col, value := range row {
			if col > 0 {
				if _, err := writer.WriteString(" "); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(writer, "%d", value); err != nil {
				return err
			}
		}
		if _, err := writer.WriteString("\n"); err != nil {
			return err
		}
	}

	return nil
}
