package backend

import (
	"context"

	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/justpranavrs/shark-tui/pkg/sharkd"
)

// ReadPackets retrieves packet summaries from sharkd for the given display
// filter and returns them as packets.
func ReadPackets(ctx context.Context, client *sharkd.SharkdClient, displayFilter string) ([]dto.Packet, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	response, err := client.Frames(sharkd.FramesParams{Filter: displayFilter})
	if err != nil {
		return nil, err
	}

	if len(response.Result) == 0 {
		return []dto.Packet{}, nil
	}

	packets := make([]dto.Packet, len(response.Result))
	frames := make([]int, len(response.Result))
	for i, frame := range response.Result {
		packets[i] = frameToPacket(frame)
		frames[i] = frame.Num
	}

	frameResponses, err := client.FrameBatch(sharkd.FrameBatchParams{
		Frames: frames,
		Proto:  true,
		Bytes:  true,
	})
	if err != nil {
		return nil, err
	}
	for i, frameResponse := range frameResponses {
		packets[i].Details = frameResponse.Result.Tree
		packets[i].Bytes = frameResponse.Result.Bytes
	}

	return packets, nil
}

// ReadPacketsAsync reads packets in a goroutine and passes the result to
// onResult when sharkd finishes.
func ReadPacketsAsync(ctx context.Context, client *sharkd.SharkdClient, displayFilter string, onResult func([]dto.Packet, error)) {
	go func() {
		packets, err := ReadPackets(ctx, client, displayFilter)
		onResult(packets, err)
	}()
}

// frameToPacket converts a sharkd frame's columns into a packet summary.
func frameToPacket(frame sharkd.Frame) dto.Packet {
	var info dto.PacketInfo
	if len(frame.Columns) > 0 {
		info.Number = frame.Columns[0]
	}
	if len(frame.Columns) > 1 {
		info.Time = frame.Columns[1]
	}
	if len(frame.Columns) > 2 {
		info.Source = frame.Columns[2]
	}
	if len(frame.Columns) > 3 {
		info.Destination = frame.Columns[3]
	}
	if len(frame.Columns) > 4 {
		info.Protocol = frame.Columns[4]
	}
	if len(frame.Columns) > 5 {
		info.Length = frame.Columns[5]
	}
	if len(frame.Columns) > 6 {
		info.Info = frame.Columns[6]
	}

	return dto.Packet{Info: info}
}
