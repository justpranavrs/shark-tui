package backend

import (
	"context"

	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// ReadPackets retrieves packet summaries from sharkd for the given display
// filter with the given offset and limit before returning them as packets.
func ReadPackets(ctx context.Context, client *sharkd.SharkdClient, displayFilter string, skip, limit int, columns []sharkd.FrameColumn) ([]dto.Packet, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Skip and limit select the window of matching frames to load.
	response, err := client.Frames(sharkd.FramesParams{
		Filter:  displayFilter,
		Skip:    skip,
		Limit:   limit,
		Columns: columns,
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
		packets[i] = dto.Packet{Info: frame}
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
		packets[i].Followers = frameResponse.Result.Followers
	}

	return packets, nil
}

// ReadPacketsAsync reads packets in a goroutine and passes the result to
// onResult when sharkd finishes.
func ReadPacketsAsync(ctx context.Context, client *sharkd.SharkdClient, displayFilter string, skip, limit int, columns []sharkd.FrameColumn, onResult func([]dto.Packet, error)) {
	go func() {
		packets, err := ReadPackets(ctx, client, displayFilter, skip, limit, columns)
		onResult(packets, err)
	}()
}
