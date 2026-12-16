package diff

import (
	"slices"
	"testing"
)

func TestParseNumbersEachLineOnItsSide(t *testing.T) {
	raw := `diff --git a/main.go b/main.go
index 1111111..2222222 100644
--- a/main.go
+++ b/main.go
@@ -10,4 +10,4 @@ func main() {
 	a := 1
-	b := 2
+	b := 3
 	c := 4

@@ -40,2 +40,3 @@
 x
+y
 z
\ No newline at end of file
`
	f := Parse([]byte(raw))

	want := []Line{
		{Kind: Hunk, Text: "@@ -10,4 +10,4 @@ func main() {"},
		{Kind: Context, Old: 10, New: 10, Text: "\ta := 1"},
		{Kind: Removed, Old: 11, New: 11, Text: "\tb := 2"},
		{Kind: Added, New: 11, Text: "\tb := 3"},
		{Kind: Context, Old: 12, New: 12, Text: "\tc := 4"},
		{Kind: Context, Old: 13, New: 13},
		{Kind: Hunk, Text: "@@ -40,2 +40,3 @@"},
		{Kind: Context, Old: 40, New: 40, Text: "x"},
		{Kind: Added, New: 41, Text: "y"},
		{Kind: Context, Old: 41, New: 42, Text: "z"},
		{Kind: NoNewline, Text: "No newline at end of file"},
	}
	if !slices.Equal(f.Lines, want) {
		t.Fatalf("lines\n got %+v\nwant %+v", f.Lines, want)
	}
	if !slices.Equal(f.Hunks, []int{0, 6}) || f.Added != 2 || f.Removed != 1 || f.Binary {
		t.Fatalf("hunks %v added %d removed %d binary %v", f.Hunks, f.Added, f.Removed, f.Binary)
	}
	if got := f.FirstChange(); got != 11 {
		t.Fatalf("first change %d", got)
	}
}

func TestParseDetectsBinaryFiles(t *testing.T) {
	f := Parse([]byte("diff --git a/logo.png b/logo.png\nBinary files a/logo.png and b/logo.png differ\n"))
	if !f.Binary || len(f.Lines) != 0 {
		t.Fatalf("binary %v lines %d", f.Binary, len(f.Lines))
	}
}

func TestFirstChangeOfADeletionPointsWhereTheLinesWere(t *testing.T) {
	f := Parse([]byte("@@ -5,3 +5,2 @@\n a\n-b\n c\n"))
	if got := f.FirstChange(); got != 6 {
		t.Fatalf("first change %d", got)
	}
}
