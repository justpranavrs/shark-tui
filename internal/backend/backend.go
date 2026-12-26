package backend

import (
	"context"

	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/justpranavrs/shark-tui/pkg/sharkd"
)

// ReadPackets retrieves packet summaries from sharkd for the given display
// filter and returns them as packets.
func ReadPackets(ctx context.Context, client *sharkd.SharkdClient, displayFilter string) ([]dto.Packet, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	response, err := client.Frames(sharkd.FramesParams{
		Filter: displayFilter,
		Limit:  config.PacketListWindowRows,
	})
	if err != nil {
		return nil, err
	}

	if len(response.Result) == 0 {
		return []dto.Packet{}, nil
	}

	packets := make([]dto.Packet, len(response.Result))
	frameIDs := make([]int, len(response.Result))
	for i, frame := range response.Result {
		packets[i] = dto.Packet{Info: frame.Columns}
		frameIDs[i] = frame.Num
	}

	frameResponses, err := client.FrameBatch(sharkd.FrameBatchParams{
		Frames: frameIDs,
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
