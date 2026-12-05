package display

import (
	"fmt"
	"io"
	"testing"

	"git-branch-grouper-plugin/internal/config"
	"git-branch-grouper-plugin/internal/model"
)

func BenchmarkOutput(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		branches := make([]model.Branch, count)
		for i := range branches {
			branches[i] = model.Branch{Name: fmt.Sprintf("feat/team-%02d/branch-%05d", i%10, i), Group: "feat"}
		}
		b.Run(fmt.Sprintf("tree/%d", count), func(b *testing.B) {
			cfg := config.Default()
			b.ReportAllocs()
			for b.Loop() {
				if err := PrintTree(io.Discard, model.BuildTree(branches), cfg, false, false); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("json/%d", count), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := PrintList(io.Discard, branches, true, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
