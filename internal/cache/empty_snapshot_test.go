package cache

import (
	"context"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/shurshun/domain-harvester/internal/harvester/types"
	"github.com/shurshun/domain-harvester/internal/metrics"
)

func TestUpdatePublishesEmptySnapshotAfterLastSourceCleared(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dc, err := Init(ctx, &fakeWhois{}, Options{
		RebuildInterval:  time.Hour,
		DebounceInterval: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	cache := dc.(*DomainCache)
	if cache.HasSynced() {
		t.Fatal("cache must not be synced before a source reports")
	}
	exporter := metrics.NewDomainExporter(dc)
	metricsCount := func() int {
		return testutil.CollectAndCount(exporter, "domain_expiry_days", "domain_last_updated", "domain_update_error")
	}

	cache.Update("cluster", []*types.Domain{{Name: "cluster.example", DisplayName: "cluster.example", Source: "cluster"}})
	cache.Update("config", []*types.Domain{{Name: "config.example", DisplayName: "config.example", Source: "config"}})
	waitFor(t, func() bool { return len(cache.GetDomains()) == 2 })
	if got := metricsCount(); got != 6 {
		t.Fatalf("both sources: got %d per-domain metrics, want 6", got)
	}

	cache.Update("cluster", nil)
	waitFor(t, func() bool {
		domains := cache.GetDomains()
		return len(domains) == 1 && domains[0].Name == "config.example"
	})
	if got := metricsCount(); got != 3 {
		t.Fatalf("after removing cluster: got %d per-domain metrics, want 3", got)
	}

	cache.Update("config", []*types.Domain{})
	waitFor(t, func() bool { return len(cache.GetDomains()) == 0 })
	if got := metricsCount(); got != 0 {
		t.Fatalf("after removing last source: got %d per-domain metrics, want 0", got)
	}
	if !cache.HasSynced() {
		t.Fatal("empty reported view must remain synced")
	}

	cache.Update("cluster", []*types.Domain{{Name: "new.example", DisplayName: "new.example", Source: "cluster"}})
	waitFor(t, func() bool {
		domains := cache.GetDomains()
		return len(domains) == 1 && domains[0].Name == "new.example"
	})
	if got := metricsCount(); got != 3 {
		t.Fatalf("after adding a domain again: got %d per-domain metrics, want 3", got)
	}
}
