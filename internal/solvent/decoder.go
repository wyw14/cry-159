package solvent

import (
	"errors"
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"

	"oilseed/internal/model"
)

func EncodeFrame(frame model.FlowFrame) ([]byte, error) {
	if err := frame.Validate(); err != nil {
		return nil, err
	}
	body := fmt.Sprintf("%s|%d|%d", frame.RouteID, frame.Sequence, frame.LitersPerMinute)
	checksum := crc32.ChecksumIEEE([]byte(body))
	return []byte(fmt.Sprintf("%s|%08x\n", body, checksum)), nil
}

func DecodeFrame(payload []byte) (model.FlowFrame, error) {
	text := strings.TrimSuffix(string(payload), "\n")
	parts := strings.Split(text, "|")
	if len(parts) != 4 {
		return model.FlowFrame{}, errors.New("flow frame field count mismatch")
	}
	sequence, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return model.FlowFrame{}, fmt.Errorf("flow sequence: %w", err)
	}
	flow, err := strconv.Atoi(parts[2])
	if err != nil {
		return model.FlowFrame{}, fmt.Errorf("flow value: %w", err)
	}
	written, err := strconv.ParseUint(parts[3], 16, 32)
	if err != nil {
		return model.FlowFrame{}, fmt.Errorf("flow crc: %w", err)
	}
	body := strings.Join(parts[:3], "|")
	actual := crc32.ChecksumIEEE([]byte(body))
	if uint32(written) != actual {
		return model.FlowFrame{}, errors.New("crc mismatch")
	}
	frame := model.FlowFrame{RouteID: parts[0], Sequence: sequence, LitersPerMinute: flow, CRC: uint32(written)}
	if err := frame.Validate(); err != nil {
		return model.FlowFrame{}, err
	}
	return frame, nil
}

