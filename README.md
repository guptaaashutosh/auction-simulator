# Auction Simulator

A high-performance concurrent auction simulation system built in Go. This simulator allows you to run multiple parallel auctions with configurable parameters to test bidding strategies, system performance, and auction outcomes.

## Overview

The Auction Simulator creates a configurable number of simultaneous auctions, each with its own set of randomly generated attributes. Multiple bidders participate in each auction with customizable bidding probabilities. The system leverages Go's concurrency model with goroutines to simulate real-world parallel auction scenarios.

## Features

* Run multiple concurrent auctions with configurable parameters
* Configure the number of bidders per auction
* Set custom timeout duration for auctions
* Adjust bid probability for more realistic simulation
* Cross-platform resource detection and standardization
* Detailed JSON output for each auction and summary statistics
* Randomized bidding behavior with configurable parameters

## Project Structure

* `/cmd` - Main application entry point
* `/models` - Data structures for auctions and bids
* `/resource` - Platform-specific resource detection for standardization
* `/simulator` - Core auction simulation logic
* `/outputs` - Generated auction results and summary statistics

## Installation

### Prerequisites

* Go 1.18 or higher

### Steps

1. Clone the repository

   ```bash
   git clone https://github.com/guptaaashutosh/auction-simulator.git
   cd auction-simulator
   ```

2. Build the project

   ```bash
   go build -o auction-simulator ./cmd/main.go
   ```

## Usage

Run the simulator with default parameters:

```bash
./auction-simulator
```

### Command-line Options

* `-auctions int` - Number of concurrent auctions (default: 40)
* `-bidders int` - Number of bidders per auction (default: 100)
* `-timeout duration` - Timeout per auction (default: 3s)
* `-outdir string` - Directory for outputs (default: "outputs")
* `-bidprob float` - Probability (0..1) that a bidder will participate (default: 0.8)
* `-refvcpu int` - Reference vCPU count for resource standardization (default: 4)
* `-refram float` - Reference RAM (GB) for resource standardization (default: 8.0)

### Examples

Run 20 auctions with 50 bidders each:

```bash
./auction-simulator -auctions 20 -bidders 50
```

Run auctions with a 5-second timeout and 90% bid probability:

```bash
./auction-simulator -timeout 5s -bidprob 0.9
```

## Output

The simulator generates JSON files for each auction and a summary file:

* `outputs/auction_001.json`, `auction_002.json`, etc. - Individual auction results
* `outputs/summary.json` - Overall simulation summary

### Auction Result Format

Each auction result includes:

* Auction ID
* Random attributes that affect bidding
* Start and end timestamps
* Timeout duration
* List of all bids with timestamps
* Winner information (highest bidder)
* Auction configuration parameters

### Summary Format

The summary includes:

* Start and end timestamps for the entire simulation
* Total elapsed time
* Number of auctions and bidders
* Timeout and bid probability settings
* Resource standardization information

## How It Works

1. The main program spawns multiple goroutines, each simulating an auction
2. Each auction has a configurable number of bidders (also goroutines)
3. Bidders decide whether to bid based on the bid probability
4. Bidders that participate calculate a delay before submitting their bid
5. After the auction timeout, the highest bid wins
6. Results are written to JSON files in the output directory

## Resource Standardization

The simulator includes a resource detection system that measures the host system's resources (CPU cores and RAM) against reference values. This allows for standardizing performance metrics across different machines, making benchmark results more comparable.

---

## Connect with Me

* [LinkedIn](https://www.linkedin.com/in/aashutosh-gupta-06a8b7210)
* [GitHub](https://github.com/guptaaashutosh)