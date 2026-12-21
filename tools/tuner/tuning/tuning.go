package tuning

import (
	"math"
)

const (
	// NumLinesInBatch determines how the epd file is split into batches. A batch
	// completion implies the coefficients update.
	NumLinesInBatch = 1_000_000

	// Perturbation
	Epsilon = 0.001

	Beta1               = 0.9
	Beta2               = 0.999
	InitialLearningRate = 1.0

	// LREpsilon is the allowed MSE delta range before adaptive LR decays or
	// increases.
	LREpsilon        = 0.000_001
	LRUpEpochCount   = 10
	LRFlatEpochCount = 3
	LRUpFactor       = 1.1
	LRDownFactor     = 0.5
)

func Sigmoid(v, k float64) float64 {
	return 1 / (1 + math.Exp(-k*v/400))
}

var DefaultTargets = []string{
	"PSqT",
	"PieceValues",
	"TempoBonus",
	"MobilityKnight", "MobilityBishop", "MobilityRook",
	"Shelter", "SmallShelter", "InvalidShelter", "KingStorm",
	"KingAttackPieces", "SafeChecks", "UnsafeChecks", "KingOpenFile",
	"ProtectedPasser", "PasserKingDist", "PasserRank", "DoubledPawns", "IsolatedPawns", "Phalanx",
	"Threats", "SafePawnThreats",
	"KnightOutpost", "KnightBehindPawn",
	"BishopPair", "BishopOutpost", "OppositeColoredBishops",
	"ConnectedRooks", "RookOnOpen", "RookOnSemiOpen",
	"PawnlessFlank",
	"InsufficientMinor", "KRvKN", "KRvKB", "KRNvKR", "KRBvKR",
}
