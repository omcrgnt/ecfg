package ecfgtool

import (
	"testing"
)

func TestCollectTemplateEntries_genericBuildConfigReceiver(t *testing.T) {
	const (
		pkgPath  = "github.com/omcrgnt/ecfg/internal/testdata"
		typeName = "AppResourcesGenericFixture"
		prefix   = "FIX"
	)
	entries, err := CollectTemplateEntries(pkgPath, typeName, prefix)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("entries: %+v", entries)
	}
	keys := map[string]bool{}
	for _, e := range entries {
		keys[e.EnvKey] = true
	}
	for _, want := range []string{
		"FIX_SERVER_HTTP_ITEM_LABEL",
		"FIX_SERVER_HTTP_ITEM_HOST",
		"FIX_SERVER_HTTP_ITEM_PORT",
	} {
		if !keys[want] {
			t.Fatalf("missing %s in %+v", want, entries)
		}
	}
}
