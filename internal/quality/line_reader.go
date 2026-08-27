package quality

import (
	"bufio"
	"errors"
	"io"
)

type LineReader struct {
	reader *bufio.Reader
}

func NewLineReader(reader io.Reader, bufferSize int) (*LineReader, error) {
	if reader == nil {
		return nil, errors.New("quality reader is required")
	}
	if bufferSize < 16 {
		return nil, errors.New("quality buffer is too small")
	}
	return &LineReader{reader: bufio.NewReaderSize(reader, bufferSize)}, nil
}

func (r *LineReader) Next() ([]byte, error) {
	line, err := r.reader.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return nil, errors.New("quality line exceeds analyzer buffer")
	}
	if len(line) == 0 && errors.Is(err, io.EOF) {
		return nil, io.EOF
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if line[len(line)-1] != '\n' {
		return nil, errors.New("quality line is not terminated")
	}
	stable := append([]byte(nil), line...)
	return stable, nil
}

func ReadAllLines(reader io.Reader, bufferSize int) ([][]byte, error) {
	stream, err := NewLineReader(reader, bufferSize)
	if err != nil {
		return nil, err
	}
	result := [][]byte{}
	for {
		line, err := stream.Next()
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		if err != nil {
			return nil, err
		}
		result = append(result, line)
	}
}
