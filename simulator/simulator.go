package simulator

import (
	"auction-simulator/models"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

func RunAuction(ctx context.Context, auctionID int, bidders int, timeout time.Duration, attributes map[string]float64, outDir string, bidProbability float64) (models.AuctionResult, error) {
	start := time.Now()
	startISO := start.UTC().Format(time.RFC3339Nano)

	// buffer sized to bidders so bidders can send without blocking
	bidCh := make(chan models.Bid, bidders)

	// context for this auction with timeout
	aCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var bWg sync.WaitGroup
	// spawn bidders
	for b := 0; b < bidders; b++ {
		bWg.Add(1)
		go func(bidderID int) {
			defer bWg.Done()
			// each goroutine gets its own random bid 
			r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(bidderID)*7919)) // bidder get specific offset multiplied by 7919 (a prime)
			
			// skip bidding based on bidProbability
			if r.Float64() > bidProbability {
				return
			}

			// max delay is 95% of timeout to ensure bid before auction ends
			maxDelay := float64(timeout.Milliseconds()) * 0.95
			delay := time.Duration(r.Float64()*maxDelay) * time.Millisecond

			// wait either for the delay or early auction cancellation
			select {
			case <-time.After(delay):
			case <-aCtx.Done():
				return
			}

			// simple bid logic: base is sum(attributes) modulo and add random increment
			sumAttr := 0.0
			for _, v := range attributes {
				sumAttr += v
			}
			basePrice := 10.0 + math.Mod(sumAttr, 50.0)
			bidValue := math.Round((basePrice+r.Float64()*100.0)*100.0) / 100.0

			b := models.Bid{
				BidderID: bidderID,
				Bid:      bidValue,
				Time:     time.Now().UTC().Format(time.RFC3339Nano),
			}

			// try to send or exit if auction closed
			select {
			case <-aCtx.Done():
				return
			case bidCh <- b:
				return
			}
		}(b)
	}

	// wait for auction timeout
	<-aCtx.Done()

	// wait for bidders to complete
	bWg.Wait()
	close(bidCh)

	// collect bids
	var bids []models.Bid
	for b := range bidCh {
		bids = append(bids, b)
	}

	// determine winner (highest bid)
	var winner *models.Bid
	if len(bids) > 0 {
		maxIdx := 0
		for i := 1; i < len(bids); i++ {
			if bids[i].Bid > bids[maxIdx].Bid {
				maxIdx = i
			}
		}
		winner = &bids[maxIdx]
	}

	end := time.Now()
	endISO := end.UTC().Format(time.RFC3339Nano)

	result := models.AuctionResult{
		AuctionID:      auctionID,
		Attributes:     attributes,
		StartTime:      startISO,
		EndTime:        endISO,
		TimeoutSec:     timeout.Seconds(),
		Bids:           bids,
		Winner:         winner,
		NumBidders:     bidders,
		BidProbability: bidProbability,
	}

	// create outputs directory if needed
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return result, err
	}
	filename := filepath.Join(outDir, fmt.Sprintf("auction_%03d.json", auctionID))
	f, err := os.Create(filename)
	if err != nil {
		return result, err
	}
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		_ = f.Close()
		return result, err
	}
	_ = f.Close()

	fmt.Printf("[Auction %03d] done: bids=%d winner=%v\n", auctionID, len(bids), *winner)
	return result, nil
}
