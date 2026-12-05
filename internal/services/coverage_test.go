package services

import "testing"

func TestCoverageSimilarity(t *testing.T) {
	seed := Article{FeedID: 1, Title: "OpenAI releases new powerful language model today", Published: "2026-12-01T10:00:00Z"}
	tests := []struct {
		title, date string
		want        bool
	}{{"OpenAI releases powerful new language model", "2026-12-02T10:00:00Z", true}, {"OpenAI releases powerful new language model", "2026-01-01T10:00:00Z", false}, {"Apple launches new laptop computer today", "2026-12-01T11:00:00Z", false}, {"OpenAI releases powerful new language model 2027", "2026-12-01T11:00:00Z", false}}
	for _, tc := range tests {
		if got := similarCoverage(seed, Article{FeedID: 2, Title: tc.title, Published: tc.date}); got != tc.want {
			t.Fatalf("%s got %v", tc.title, got)
		}
	}
}

func TestCoverageKeepsShortModelAndVersionNumbers(t *testing.T) {
	for _, fixture := range []struct {
		name, first, second string
		want                bool
	}{
		{"one digit differs", "Apple unveils iPhone 6 with improved camera features", "Apple unveils iPhone 7 with improved camera features", false},
		{"two digits differ", "Apple unveils iPhone 16 with improved camera features", "Apple unveils iPhone 17 with improved camera features", false},
		{"short mixed model differs", "Apple unveils X1 with improved camera features", "Apple unveils X2 with improved camera features", false},
		{"same one digit", "Apple unveils iPhone 6 with improved camera features", "Apple unveils improved iPhone 6 camera features", true},
		{"same two digits", "Apple unveils iPhone 16 with improved camera features", "Apple unveils improved iPhone 16 camera features", true},
		{"dotted version order differs", "Software version 1.2 improves camera processing performance", "Software version 2.1 improves camera processing performance", false},
		{"same dotted version", "Software version 1.2 improves camera processing performance", "Software version 1.2 improves processing camera performance", true},
		{"multiple dotted versions differ", "Software update 1.2 replaces version 3.4 with improved camera features", "Software update 1.4 replaces version 3.2 with improved camera features", false},
		{"underscore version order differs", "Software version 1_2 improves camera processing performance", "Software version 2_1 improves camera processing performance", false},
		{"slash version order differs", "Software version 1/2 improves camera processing performance", "Software version 2/1 improves camera processing performance", false},
		{"hyphen version order differs", "Software version 1-2 improves camera processing performance", "Software version 2-1 improves camera processing performance", false},
		{"same number different mixed model", "Apple unveils V1 with improved camera features", "Apple unveils X1 with improved camera features", false},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			first := Article{FeedID: 1, Title: fixture.first, Published: "2026-12-01T10:00:00Z"}
			second := Article{FeedID: 2, Title: fixture.second, Published: "2026-12-01T11:00:00Z"}
			if got := similarCoverage(first, second); got != fixture.want {
				t.Fatalf("got %v, want %v for %q and %q", got, fixture.want, fixture.first, fixture.second)
			}
		})
	}
}
