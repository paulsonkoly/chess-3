package shim

import (
	pb "github.com/paulsonkoly/chess-3/tools/datagen/grpc/datagen"
)

type GameConfig struct {
	SoftNodes int
	HardNodes int

	Draw       bool
	DrawAfter  int
	DrawMargin int
	DrawCount  int

	Win       bool
	WinAfter  int
	WinMargin int
	WinCount  int

	OpeningDepth     int
	OpeningMargin    int
	OpeningAlternate bool

	FilterNoisy   bool
	FilterMate    bool
	FilterInCheck bool

	SamplePerGame int

	TBCorrect bool

	SamplePhase     bool
	SampleOutcome   bool
	SampleImbalance bool
}

func GameConfigFromProto(g *pb.Config) GameConfig {
	return GameConfig{
		SoftNodes:        int(g.GetSoftNodes()),
		HardNodes:        int(g.GetHardNodes()),
		Draw:             g.GetDraw(),
		DrawAfter:        int(g.GetDrawAfter()),
		DrawMargin:       int(g.GetDrawMargin()),
		DrawCount:        int(g.GetDrawCount()),
		Win:              g.GetWin(),
		WinAfter:         int(g.GetWinAfter()),
		WinMargin:        int(g.GetWinMargin()),
		WinCount:         int(g.GetWinCount()),
		OpeningDepth:     int(g.GetOpeningDepth()),
		OpeningMargin:    int(g.GetOpeningMargin()),
		OpeningAlternate: g.GetOpeningAlternate(),
		FilterNoisy:      g.GetFilterNoisy(),
		FilterMate:       g.GetFilterMate(),
		FilterInCheck:    g.GetFilterInCheck(),
		SamplePerGame:    int(g.GetSamplePerGame()),
		TBCorrect:        g.GetTbCorrect(),
		SamplePhase:      g.GetSamplePhase(),
		SampleOutcome:    g.GetSampleOutcome(),
		SampleImbalance:  g.GetSampleImbalance(),
	}
}

func (g GameConfig) Proto() *pb.Config {
	return &pb.Config{
		SoftNodes:        int32(g.SoftNodes),
		HardNodes:        int32(g.HardNodes),
		Draw:             g.Draw,
		DrawAfter:        int32(g.DrawAfter),
		DrawMargin:       int32(g.DrawMargin),
		DrawCount:        int32(g.DrawCount),
		Win:              g.Win,
		WinAfter:         int32(g.WinAfter),
		WinMargin:        int32(g.WinMargin),
		WinCount:         int32(g.WinCount),
		OpeningDepth:     int32(g.OpeningDepth),
		OpeningMargin:    int32(g.OpeningMargin),
		OpeningAlternate: g.OpeningAlternate,
		FilterNoisy:      g.FilterNoisy,
		FilterMate:       g.FilterMate,
		FilterInCheck:    g.FilterInCheck,
		SamplePerGame:    int32(g.SamplePerGame),
		TbCorrect:        g.TBCorrect,
		SamplePhase:      g.SamplePhase,
		SampleOutcome:    g.SampleOutcome,
		SampleImbalance:  g.SampleImbalance,
	}
}
