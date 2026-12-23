package enh

import (
	"math"
	"strings"
	"unicode"
)

func normalizeTitle(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func runeBigrams(value string) map[string]struct{} {
	runes := []rune(value)
	out := map[string]struct{}{}
	if len(runes) < 2 {
		return out
	}
	for i := 0; i < len(runes)-1; i++ {
		out[string(runes[i:i+2])] = struct{}{}
	}
	return out
}

// TitleSimilarity compares two titles after removing whitespace/punctuation.
// Exact matches score 1, containment scores 0.86, otherwise bigram Dice.
func TitleSimilarity(a, b string) float64 {
	na, nb := normalizeTitle(a), normalizeTitle(b)
	if na == "" || nb == "" {
		return 0
	}
	if na == nb {
		return 1
	}
	if strings.Contains(na, nb) || strings.Contains(nb, na) {
		return 0.86
	}
	ra, rb := []rune(na), []rune(nb)
	if len(ra) == 1 || len(rb) == 1 {
		return 0
	}
	ga, gb := runeBigrams(na), runeBigrams(nb)
	if len(ga) == 0 || len(gb) == 0 {
		return 0
	}
	common := 0
	for g := range ga {
		if _, ok := gb[g]; ok {
			common++
		}
	}
	return 2 * float64(common) / float64(len(ga)+len(gb))
}

func yearScore(parsedYear, candidateYear int) float64 {
	if parsedYear <= 0 {
		return 0.6
	}
	if candidateYear <= 0 {
		return 0.3
	}
	diff := parsedYear - candidateYear
	if diff < 0 {
		diff = -diff
	}
	switch {
	case diff == 0:
		return 1
	case diff == 1:
		return 0.82
	case diff == 2:
		return 0.55
	case diff <= 4:
		return 0.25
	default:
		return 0
	}
}

// ScoreCandidate scores one TMDB candidate against a parsed file name:
// 0.62 title similarity + 0.23 year proximity + 0.10 type hint + 0.05 popularity.
func ScoreCandidate(parsed ParsedName, candidate TMDBCandidate) float64 {
	if candidate.TMDBID <= 0 {
		return 0
	}
	title := math.Max(TitleSimilarity(parsed.Query, candidate.Title), TitleSimilarity(parsed.Query, candidate.OriginalTitle))
	ys := yearScore(parsed.Year, candidate.Year)
	typeScore := 0.5
	if parsed.IsTV {
		if candidate.MediaType == "tv" {
			typeScore = 1
		} else {
			typeScore = 0
		}
	} else if candidate.MediaType == "movie" {
		typeScore = 1
	} else {
		typeScore = 0.4
	}
	popScore := 0.0
	if candidate.Popularity > 0 {
		popScore = math.Min(1, math.Log1p(candidate.Popularity)/math.Log1p(500))
	}
	score := 0.62*title + 0.23*ys + 0.10*typeScore + 0.05*popScore
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

// BestCandidate returns the highest scoring candidate and whether it reaches
// minScore (auto match) or should stay pending.
func BestCandidate(parsed ParsedName, candidates []TMDBCandidate, minScore float64) (TMDBCandidate, float64, bool) {
	var best TMDBCandidate
	bestScore := 0.0
	for _, candidate := range candidates {
		score := ScoreCandidate(parsed, candidate)
		if score > bestScore {
			best = candidate
			bestScore = score
		}
	}
	if best.TMDBID == 0 {
		return TMDBCandidate{}, 0, false
	}
	return best, bestScore, bestScore >= minScore
}
