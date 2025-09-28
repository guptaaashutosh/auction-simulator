package main

import (
	"auction-simulator/resource"
	"auction-simulator/simulator"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func generateAttributes(n int, rnd *rand.Rand) map[string]float64 {
	attrs := make(map[string]float64, n)
	for i := 0; i < n; i++ {
		attrs[fmt.Sprintf("attr_%02d", i)] = math.Round(rnd.Float64()*1e6) / 1e6
	}
	return attrs
}

func main() {
	// command-line flags
	auctions := flag.Int("auctions", 40, "number of concurrent auctions")
	bidders := flag.Int("bidders", 100, "number of bidders per auction")
	timeout := flag.Duration("timeout", 3*time.Second, "timeout per auction")
	outDir := flag.String("outdir", "outputs", "directory for outputs")
	bidProb := flag.Float64("bidprob", 0.8, "probability (0..1) that a bidder will participate")
	refVCPU := flag.Int("refvcpu", 4, "reference vCPU count for resource standardization")
	refRAM := flag.Float64("refram", 8.0, "reference RAM (GB) for resource standardization")
	flag.Parse()

	// resource report
	report, _ := resource.ResourceReport(*refVCPU, *refRAM)
	rptJSON, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println("Resource standardization report:")
	fmt.Println(string(rptJSON))

	// prepare attributes for each auction
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	attrLists := make([]map[string]float64, *auctions)
	for i := 0; i < *auctions; i++ {
		attrLists[i] = generateAttributes(20, rnd)
	}

	// global start time = start of first auction
	globalStart := time.Now()
	globalStartISO := globalStart.UTC().Format(time.RFC3339Nano)
	fmt.Printf("Starting %d auctions at %s\n", *auctions, globalStartISO)

	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < *auctions; i++ {
		wg.Add(1)
		attrs := attrLists[i]
		auctionID := i + 1
		go func(aid int, attrs map[string]float64) {
			defer wg.Done()
			_, err := simulator.RunAuction(ctx, aid, *bidders, *timeout, attrs, *outDir, *bidProb)
			if err != nil {
				fmt.Fprintf(os.Stderr, "auction %d error: %v\n", aid, err)
			}
		}(auctionID, attrs)
	}

	// wait for all auctions
	wg.Wait()

	globalEnd := time.Now()
	globalEndISO := globalEnd.UTC().Format(time.RFC3339Nano)
	elapsed := globalEnd.Sub(globalStart).Seconds()
	fmt.Printf("All auctions completed at %s — elapsed=%.3fs\n", globalEndISO, elapsed)

	// write summary
	summary := map[string]interface{}{
		"start":                    globalStartISO,
		"end":                      globalEndISO,
		"elapsed_seconds":          elapsed,
		"auctions":                 *auctions,
		"bidders_per_auction":      *bidders,
		"timeout_seconds":          flag.Lookup("timeout").Value.String(),
		"bid_probability":          *bidProb,
		"resource_standardization": report,
	}
	if err := os.MkdirAll(*outDir, 0o755); err == nil {
		fn := filepath.Join(*outDir, "summary.json")
		if f, err := os.Create(fn); err == nil {
			enc := json.NewEncoder(f)
			enc.SetIndent("", "  ")
			_ = enc.Encode(summary)
			_ = f.Close()
		}
	}

	fmt.Printf("Summary written to %s/summary.json\n", *outDir)
}
