package shim

import (
	"github.com/paulsonkoly/chess-3/chess"
	"github.com/paulsonkoly/chess-3/move"
	pb "github.com/paulsonkoly/chess-3/tools/datagen2/grpc/datagen"
)

type Positions struct {
	Positions []Position
}

type Position struct {
	FEN   string
	BM    move.Move
	Score chess.Score
	WDL   WDL
	BinIx int
}

func (p Positions) Proto() *pb.Positions {
	out := &pb.Positions{Positions: make([]*pb.Position, 0, len(p.Positions))}
	for _, pos := range p.Positions {
		out.Positions = append(out.Positions, &pb.Position{
			Fen:      pos.FEN,
			Wdl:      int32(pos.WDL),
			BestMove: int32(pos.BM),
			Score:    int32(pos.Score),
			Bucket:   int32(pos.BinIx),
		})
	}
	return out
}

func PositionsFromProto(in *pb.Positions) *Positions {
	out := &Positions{Positions: make([]Position, 0, len(in.GetPositions()))}
	for _, p := range in.GetPositions() {
		out.Positions = append(out.Positions, Position{
			FEN:   p.GetFen(),
			WDL:   WDL(p.GetWdl()),
			BM:    move.Move(p.GetBestMove()),
			Score: chess.Score(p.GetScore()),
			BinIx: int(p.GetBucket()),
		})
	}
	return out
}

type WDL byte

const (
	Draw = WDL(iota)
	WhiteWins
	BlackWins
)
