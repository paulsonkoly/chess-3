package eval

import . "github.com/paulsonkoly/chess-3/chess"

type CoeffSet struct {
	// PSqT is tapered piece square tables.
	PSqT [6][64]ScorePair

	// PieceValues is tapered piece values between middle game and end game.
	PieceValues [7]ScorePair

	// TempoBonus is the advantage of the side to move.
	TempoBonus ScorePair

	// KingAttackPieces is the bonus per piece type if piece is attacking a square in the enemy king's neighborhood.
	KingAttackPieces [4]ScorePair
	// SafeChecks is the bonus per piece type for being able to give a safe check.
	SafeChecks [4]ScorePair
	// UnsafeChecks is the bonus per piece type for being able to give an unsafe check.
	UnsafeChecks [4]ScorePair
	// KingOpenFile is the bonus for enemy king missing shelter pawn, per 3 files.
	KingOpenFile [3]ScorePair
	// Shelter is the reduction on the king attack indexed by the formation of the sheltering pawns.
	Shelter [64]ScorePair
	// SmallShelter is the reduction on the king attack when on edge file indexed by the formation of the sheltering pawns.
	SmallShelter [16]ScorePair
	// InvalidShelter is the reduction on the king attack when in enemy territory.
	InvalidShelter ScorePair
	// KingStorm is the bonus pawn storming the opponent's king, per 3 files per pawn distance.
	KingStorm [3][7]ScorePair

	// PawnlessFlank is the penalty for a king being on a pawnless flank.
	PawnlessFlank ScorePair

	// Mobility* is per piece mobility bonus.
	MobilityKnight [9]ScorePair
	MobilityBishop [14]ScorePair
	MobilityRook   [15]ScorePair

	// KnightOutpost is a per square bonus for a knight being on an outpost, only
	// counting the 5 ranks covering sideOfBoard.
	KnightOutpost [40]ScorePair
	// Knight is behind an either enemy, or friendly pawn.
	KnightBehindPawn ScorePair

	// BishopPair is the bonus for bishop pair per friendly pawn count.
	BishopPair [9]Score
	// Bishop outpost is the bonus for a bishop being on an outpost square.
	BishopOutpost ScorePair
	// OppositeColoredBishops is the scale factor for opposite colored bishop drawishness.
	// Indexed by other piece presence: nothing, pair of knights, rooks, queens; and pawn count difference.
	OppositeColoredBishops [3][4]Score

	// ConnectedRooks is the bonus if rooks are connected.
	ConnectedRooks ScorePair
	// RookOnOpen is the bonus for rook on open file.
	RookOnOpen ScorePair
	// RookOnSemiOpen is the bonus for rook on semi-open file.
	RookOnSemiOpen ScorePair

	// ProtectedPasser is the bonus for each protected passed pawn.
	ProtectedPasser ScorePair
	// PasserKingDist is the bonus for our king being close / enemy king being far from passed pawn.
	PasserKingDist ScorePair
	// PasserRank is the bonus for the passed pawn being on a specific rank.
	PasserRank [6]ScorePair
	// DoubledPawns is the penalty per doubled pawn (count of non-frontline pawns ie. the pawns in the pawn rearspan).
	DoubledPawns ScorePair
	// IsolatedPawns is the penalty per isolated pawns.
	IsolatedPawns ScorePair
	// Phalanx is the per rank bonus for phalanx pawns.
	Phalanx [7]ScorePair

	// SafePawnThreats is the bonus for a safe - either unattacked or defended pawn attacking an enemy (non-pawn) piece.
	SafePawnThreats ScorePair
	//Threats is the bonus for threatening an enemy piece.
	Threats ScorePair

	// InsufficientMinor is the score reduction factor for the strong side only having a minor piece.
	InsufficientMinor Score
	// KRvKN is the score reduction factor for the side with a rook for KRvKN endgame.
	KRvKN Score
	// KRvKB is the score reduction factor for the side with a rook for KRvKB endgame.
	KRvKB Score
	// KRNvKR is the score reduction factor for the side of RN versus R.
	KRNvKR Score
	// KRBvKR is the score reduction factor for the side of RB versus R.
	KRBvKR Score
}
