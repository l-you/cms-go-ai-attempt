package main

import (
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestCoverageCompletenessUsesActualSourceBodies(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		source  string
		present bool
		pass    bool
	}{
		{"covered", "package fixture\nfunc value() int { return 1 }", true, true},
		{"omitted", "package fixture\nfunc value() int { return 1 }", false, false},
		{"declarations only", "package fixture\ntype ID int", false, true},
		{"initializer", "package fixture\nvar value = func() int { return 1 }()", false, false},
		{"ignore", "package fixture\nfunc value() int { // coverage-ignore\nreturn 1\n}", true, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			file := new(fstest.MapFile)
			file.Data = []byte(test.source)
			files := fstest.MapFS{"source.go": file}
			err := validateSource(files, "source.go", test.present)

			if (err == nil) != test.pass {
				t.Fatalf("validateSource = %v; want pass %t", err, test.pass)
			}
		})
	}
}

func TestCoverageCompletenessRejectsEmptyAndMalformedSourceSets(t *testing.T) {
	t.Parallel()

	for _, output := range []string{"", "invalid", `{"Dir":"/outside","GoFiles":["source.go"]}`} {
		err := validatePackages(t.TempDir(), []byte(output), nil)
		if err == nil {
			t.Fatal("invalid native source set passed")
		}
	}
}

func TestProfileCompletenessRequiresAtomicCMSProfiles(t *testing.T) {
	t.Parallel()

	for _, profile := range []string{
		"mode: set\ngithub.com/RevoTale/cms-go/source.go:1.1,1.2 1 1\n",
		"mode: atomic\nexample.test/other/source.go:1.1,1.2 1 1\n",
	} {
		path := filepath.Join(t.TempDir(), "cover.out")
		writeFixture(t, path, profile)

		_, err := profileFiles(path)
		if err == nil {
			t.Fatal("incompatible profile passed")
		}
	}
}
