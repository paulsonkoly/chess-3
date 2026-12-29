package tuning

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVectorRoundTripScorePairs(t *testing.T) {
	targets := []string{"PSqT", "PieceValues", "TempoBonus", "KingStorm"}
	want := EngineCoeffs()
	encoded := want.ToVector(targets)

	var got EngineRep
	got.SetVector(encoded, targets)

	assert.Equal(t, want.PSqT, got.PSqT)
	assert.Equal(t, want.PieceValues, got.PieceValues)
	assert.Equal(t, want.TempoBonus, got.TempoBonus)
	assert.Equal(t, want.KingStorm, got.KingStorm)
	assert.Len(t, got.TunedPtrs(targets), len(encoded.VectorToSlice()))
}

func TestSaveScorePairs(t *testing.T) {
	coeffs := EngineCoeffs()

	var buf bytes.Buffer
	require.NoError(t, coeffs.Save(&buf, "test.epd", 0, 0))

	src := buf.String()
	_, err := parser.ParseFile(token.NewFileSet(), "coeffs.go", src, 0)
	require.NoError(t, err)

	assert.Contains(t, src, "PSqT: [6][64]ScorePair{")
	assert.Contains(t, src, "PieceValues: [7]ScorePair{")
	assert.Contains(t, src, "TempoBonus: S(24, 21)")
	assert.NotContains(t, src, "TempoBonus: ScorePair")
	assert.NotContains(t, src, "ScorePairS(")
	assert.True(t, strings.Contains(src, "S("))
}
