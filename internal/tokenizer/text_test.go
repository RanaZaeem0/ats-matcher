package tokenizer

import "testing"

func TestParseAndFuzzyMatch(t *testing.T) {
	doc := Parse("Built C++, C#, Node.js, and CI/CD pipelines for distributed Kubernetes services.")

	for _, want := range []string{"c++", "c#", "node.js", "ci/cd", "kubernetes", "services"} {
		if _, ok := doc.UniqueTokens[want]; !ok {
			t.Fatalf("expected token %q in UniqueTokens; got %v", want, doc.UniqueTokens)
		}
	}

	if _, ok := doc.UniqueTokens["for"]; ok {
		t.Fatalf("stop word 'for' should be filtered out")
	}

	if match, ok := FuzzyMatch("service", []string{"kubernetes", "services"}, 1); !ok || match != "services" {
		t.Fatalf("expected plural fuzzy match 'services', got %q (%v)", match, ok)
	}

	if match, ok := FuzzyMatch("kubernete", []string{"kubernetes"}, 1); !ok || match != "kubernetes" {
		t.Fatalf("expected edit distance match 'kubernetes', got %q (%v)", match, ok)
	}
}
