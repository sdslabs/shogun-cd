package interpolate

import (
	"context"
	"testing"
)

func TestResolveLeavesUnknownPlaceholders(t *testing.T) {
	got, err := ResolveString(
		context.Background(),
		"build-{{run.run_number}}-{{payload.name}}",
		MapSource("run", map[string]string{"run_number": "42"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if want := "build-42-{{payload.name}}"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestResolveMap(t *testing.T) {
	got, err := ResolveMap(
		context.Background(),
		map[string]string{"A": "{{run.run_number}}", "B": "literal"},
		MapSource("run", map[string]string{"run_number": "7"}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got["A"] != "7" || got["B"] != "literal" {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestFuncSource(t *testing.T) {
	fetch := func(_ context.Context, key string) (string, error) { return "value-" + key, nil }

	got, err := ResolveString(context.Background(), "{{secrets.token}}", FuncSource("secrets", fetch))
	if err != nil {
		t.Fatal(err)
	}
	if want := "value-token"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMissingKeyReturnsError(t *testing.T) {
	if _, err := ResolveString(context.Background(), "{{run.missing}}", MapSource("run", map[string]string{})); err == nil {
		t.Fatal("expected an error for a missing key")
	}
}
