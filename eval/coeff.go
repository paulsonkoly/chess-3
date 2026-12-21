package eval

import . "github.com/paulsonkoly/chess-3/chess"

type CoeffSet struct {
	// PSqT is tapered piece square tables.
	PSqT [12][64]Score

	// PieceValues is tapered piece values between middle game and end game.
	PieceValues [2][7]Score

	// TempoBonus is the advantage of the side to move.
	TempoBonus [2]Score

	// KingAttackPieces is the bonus per piece type if piece is attacking a square in the enemy king's neighborhood.
	KingAttackPieces [2][4]Score
	// SafeChecks is the bonus per piece type for being able to give a safe check.
	SafeChecks [2][4]Score
	// UnsafeChecks is the bonus per piece type for being able to give an unsafe check.
	UnsafeChecks [2][4]Score
	// KingOpenFile is the bonus for enemy king missing shelter pawn, per 3 files.
	KingOpenFile [2][3]Score
	// Shelter is the reduction on the king attack indexed by the formation of the sheltering pawns.
	Shelter [2][64]Score
	// SmallShelter is the reduction on the king attack when on edge file indexed by the formation of the sheltering pawns.
	SmallShelter [2][16]Score
	// InvalidShelter is the reduction on the king attack when in enemy territory.
	InvalidShelter [2]Score
	// KingStorm is the bonus pawn storming the opponent's king, per 3 files per pawn distance.
	KingStorm [2][3][7]Score

	// PawnlessFlank is the penalty for a king being on a pawnless flank.
	PawnlessFlank [2]Score

	// Mobility* is per piece mobility bonus.
	MobilityKnight [2][9]Score
	MobilityBishop [2][14]Score
	MobilityRook   [2][15]Score

	// KnightOutpost is a per square bonus for a knight being on an outpost, only
	// counting the 5 ranks covering sideOfBoard.
	KnightOutpost [2][40]Score
	// Knight is behind an either enemy, or friendly pawn.
	KnightBehindPawn [2]Score

	// BishopPair is the bonus for bishop pair per friendly pawn count.
	BishopPair [9]Score
	// Bishop outpost is the bonus for a bishop being on an outpost square.
	BishopOutpost [2]Score
	// OppositeColoredBishops is the scale factor for opposite colored bishop drawishness.
	// Indexed by other piece presence: nothing, pair of knights, rooks, queens; and pawn count difference.
	OppositeColoredBishops [3][4]Score

	// ConnectedRooks is the bonus if rooks are connected.
	ConnectedRooks [2]Score
	// RookOnOpen is the bonus for rook on open file.
	RookOnOpen [2]Score
	// RookOnSemiOpen is the bonus for rook on semi-open file.
	RookOnSemiOpen [2]Score

	// ProtectedPasser is the bonus for each protected passed pawn.
	ProtectedPasser [2]Score
	// PasserKingDist is the bonus for our king being close / enemy king being far from passed pawn.
	PasserKingDist [2]Score
	// PasserRank is the bonus for the passed pawn being on a specific rank.
	PasserRank [2][6]Score
	// DoubledPawns is the penalty per doubled pawn (count of non-frontline pawns ie. the pawns in the pawn rearspan).
	DoubledPawns [2]Score
	// IsolatedPawns is the penalty per isolated pawns.
	IsolatedPawns [2]Score
	// Phalanx is the per rank bonus for phalanx pawns.
	Phalanx [2][7]Score

	// SafePawnThreats is the bonus for a safe - either unattacked or defended pawn attacking an enemy (non-pawn) piece.
	SafePawnThreats [2]Score
	//Threats is the bonus for threatening an enemy piece.
	Threats [2]Score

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
