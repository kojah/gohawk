package lifecyclefacts

import (
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestRunOnAPackageWithNoFilesExportsNothing(t *testing.T) {
	pass := &analysis.Pass{
		ExportPackageFact: func(analysis.Fact) {
			t.Error("a package with no files exported a package fact")
		},
	}
	got, err := run(pass)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	summaries, ok := got.(Summaries)
	if !ok || len(summaries) != 0 {
		t.Errorf("run = %#v, want empty Summaries", got)
	}
}
