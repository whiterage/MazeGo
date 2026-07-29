package loader

import (
	"bufio"
	"errors"
	"github.com/whiterage/MazeGo/internal/domain/model"
	"io"
	"os"
	"strconv"
	"strings"
)

func Loader(path string) (*model.Maze, error) { // for desktop
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("error reading file")
	}
	defer file.Close()
	return LoaderFromReader(file)
}

func LoaderFromReader(r io.Reader) (*model.Maze, error) { // for web
	scanner := bufio.NewScanner(r)

	if !scanner.Scan() {
		return nil, errors.New("empty file")
	}
	header := strings.Fields(scanner.Text())
	if len(header) != 2 {
		return nil, errors.New("invalid header")
	}

	rows, err := strconv.Atoi(header[0])
	if err != nil {
		return nil, errors.New("invalid rows")
	}

	cols, err := strconv.Atoi(header[1])
	if err != nil {
		return nil, errors.New("invalid cols")
	}

	maze := model.NewMaze(rows, cols)
	if err := readingWalls(scanner, maze.Right, rows, cols); err != nil {
		return nil, err
	}
	scanner.Scan()
	if err := readingWalls(scanner, maze.Bottom, rows, cols); err != nil {
		return nil, err
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return maze, nil
}

func readingWalls(scanner *bufio.Scanner, target [][]int, rows, cols int) error {
	if rows < 1 || rows > 50 || cols < 1 || cols > 50 {
		return errors.New("maze size must be between 1x1 and 50x50")
	}
	for row := range rows {
		if !scanner.Scan() {
			return errors.New("unexpected end of file while reading walls")
		}

		fields := strings.Fields(scanner.Text())
		if len(fields) != cols {
			return errors.New("wrong number of values in row")
		}

		for col := range cols {
			val, err := strconv.Atoi(fields[col])
			if err != nil {
				return err
			}
			target[row][col] = val
		}
	}

	return nil
}
