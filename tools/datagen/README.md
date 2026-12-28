# datagen

Distributed positions database generator.

Plays games on the clients and collects them in an EPD file on the server. Positions are filtered and sampled to a uniform distribution on configurable feature criteria.

> [!HINT] Normal plays starve the endgame phase sampler, to mitigate start at least one client with an endgame opening book.

## common

```
datagen [datagen flags...] [client|server] [command flags]
Usage of datagen:
  -grpcPort int
    	port for GRPC (default 9001)
  -h	help
  -log int
    	log level. Lower numbers enable more logs. see https://pkg.go.dev/log/slog#Level
  -metricsHost string
    	host to bind the metrics endpoint to (default "0.0.0.0")
  -metricsPort int
    	port for prometheus metrics endpoint (0 disables) (default 9111)
```

## server

```
Usage of server:
  -draw
    	enable draw adjudication (default true)
  -drawAfter int
    	enables draw adjudication after this many moves (default 40)
  -drawCount int
    	number of positions drawn back to back for adjudication (default 4)
  -drawMargin int
    	position considered draw with this margin in adjudication (cp) (default 50)
  -epd string
    	epd file name for the final positions database
  -filterInCheck
    	omit positions where the side to move is in check from the output (default true)
  -filterMate
    	omit positions with a mate score from the output (default true)
  -filterNoisy
    	omit noisy positions (captures, promotions) from the output (default true)
  -grpcHost string
    	grpc address to bind (default "0.0.0.0")
  -hardNodes int
    	hard node count for search (default 8000000)
  -openingAlternate
    	alternate opening depth between openingDepth and openingDepth+1
  -openingDepth int
    	number of random generated opening moves (default 8)
  -openingMargin int
    	margin for what's considered to be balanced opening, -1 to disable (cp) (default -1)
  -openingSeed uint
    	random seed used for generating openings. Default 0 is a current time based seed.
  -positions int
    	stop after this many positions have been written, 0 disables
  -sampleImbalance
    	sample positions for material imbalance
  -sampleOutcome
    	sample positions for outcome (default true)
  -samplePerGame int
    	sample this many positions per game, 0 disables (default 15)
  -samplePhase
    	sample positions for game phase (default true)
  -slack int
    	accept while a bucket is at most this far above the least filled one, bounds the final imbalance at slack+1; 0 is the strict balance policy
  -softNodes int
    	soft node count for search (default 15000)
  -tbCorrect
    	correct WDL labels with the syzygy tablebase, clients must be given tbPath
  -win
    	enable win adjudication (default true)
  -winAfter int
    	enables win adjudication after this many moves (default 40)
  -winCount int
    	number of positions won back to back for adjudication (default 4)
  -winMargin int
    	positions considered win with this margin in adjudication (cp) (default 600)
```

## Client

```
Usage of client:
  -grpcHost string
    	grpc host to dial
  -openingBook string
    	path to an epd opening book of endgame positions, empty disables; every thread starts every game from a book position
  -tbPath string
    	path to the syzygy tablebase directory for WDL correction, empty to disable
  -threads int
    	number of working threads, 0 is num cpus
```
