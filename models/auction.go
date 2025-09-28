package models

// Bid represents a single bidder's bid
type Bid struct {
	BidderID int     `json:"bidder_id"`
	Bid      float64 `json:"bid"`
	Time     string  `json:"time"`
}

// AuctionResult is written per-auction
type AuctionResult struct {
	AuctionID      int                `json:"auction_id"`
	Attributes     map[string]float64 `json:"attributes"`
	StartTime      string             `json:"start_time"`
	EndTime        string             `json:"end_time"`
	TimeoutSec     float64            `json:"timeout_seconds"`
	Bids           []Bid              `json:"bids"`
	Winner         *Bid               `json:"winner,omitempty"`
	NumBidders     int                `json:"num_bidders"`
	BidProbability float64            `json:"bid_probability"`
}
