package enh

import "testing"

func TestTitleSimilarityAndScoring(t *testing.T) {
	if got := TitleSimilarity("Dune Prophecy", "Dune: Prophecy"); got != 1 {
		t.Fatalf("exact normalized similarity = %v, want 1", got)
	}
	if got := TitleSimilarity("沙丘：预言", "沙丘预言"); got != 1 {
		t.Fatalf("chinese normalized similarity = %v, want 1", got)
	}
	if got := TitleSimilarity("Dune Prophecy", "Interstellar"); got >= 0.5 {
		t.Fatalf("unrelated similarity too high: %v", got)
	}
	parsed := ParsedName{Query: "Dune Prophecy", Year: 2024, Season: 1, Episode: 3, IsTV: true}
	tv := TMDBCandidate{TMDBID: 1, MediaType: "tv", Title: "Dune: Prophecy", OriginalTitle: "Dune: Prophecy", Year: 2024, Popularity: 80}
	movieWrongType := TMDBCandidate{TMDBID: 2, MediaType: "movie", Title: "Dune: Prophecy", Year: 2024, Popularity: 80}
	wrongYear := TMDBCandidate{TMDBID: 3, MediaType: "tv", Title: "Dune: Prophecy", Year: 1998, Popularity: 80}
	if ScoreCandidate(parsed, tv) <= ScoreCandidate(parsed, movieWrongType) {
		t.Fatal("tv hint should prefer tv candidate")
	}
	if ScoreCandidate(parsed, tv) <= ScoreCandidate(parsed, wrongYear) {
		t.Fatal("matching year should beat a far-off year")
	}
	best, score, matched := BestCandidate(parsed, []TMDBCandidate{movieWrongType, wrongYear, tv}, 0.6)
	if !matched || best.TMDBID != 1 || score < 0.6 {
		t.Fatalf("best = %+v score=%v matched=%v", best, score, matched)
	}
	if _, _, matched := BestCandidate(parsed, []TMDBCandidate{{TMDBID: 9, MediaType: "tv", Title: "Completely Different", Year: 1970}}, 0.6); matched {
		t.Fatal("unrelated candidate should stay pending")
	}
}
