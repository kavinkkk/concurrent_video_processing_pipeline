# concurrent_video_processing_pipeline
Go-based concurrency use case that simulates how a video-processing system can handle multiple video requests simultaneously. The system uses goroutines, channels, worker pools, and WaitGroups to process videos through three stages: video transcoding, thumbnail generation, and user notification.
# Concurrent Video Processing Pipeline in Go

## Overview

This project demonstrates a practical use case for **Go concurrency
using goroutines and channels**.

The application simulates a backend video-processing system where
multiple videos are submitted for processing. Instead of processing
videos sequentially, the system uses multiple worker goroutines and
channels to process different stages concurrently.

The simulated pipeline is:

``` text
Video Upload
     |
     v
Jobs Channel
     |
     v
Transcoder Worker Pool
     |
     v
Results Channel
     |
     v
Thumbnail Worker Pool
     |
     v
Notifications Channel
     |
     v
Notification Worker Pool
     |
     v
Completed Channel
     |
     v
Processing Summary
```

The actual video, thumbnail, and notification operations are simulated
using `time.Sleep()`. The objective is to demonstrate the concurrency
architecture rather than perform real multimedia processing.

## Use Case

Consider a streaming platform where multiple users upload videos. Each
uploaded video needs to go through:

1.  Transcoding
2.  Thumbnail generation
3.  User notification

A sequential implementation would process videos one after another. This
implementation uses concurrent workers so that independent jobs can
overlap.

``` text
                Video Requests
                      |
                      v
                Jobs Channel
                      |
          +-----------+-----------+
          |           |           |
          v           v           v
       Worker 1    Worker 2    Worker 3
       Video 1     Video 2     Video 3
          |           |           |
          +-----------+-----------+
                      |
                      v
                Results Channel
                      |
                      v
             Thumbnail Workers
                      |
                      v
            Notifications Channel
                      |
                      v
           Notification Workers
```

## Key Go Concepts

### Goroutines

Workers run concurrently using the `go` keyword:

``` go
go transcoderWorker(...)
```

### Channels

Channels allow goroutines to communicate:

``` go
jobs := make(chan Video)
results := make(chan Video)

jobs <- video
video := <-jobs
```

### Worker Pool

The application uses a fixed number of workers:

-   3 transcoder workers
-   2 thumbnail workers
-   2 notification workers

This provides controlled concurrency instead of creating a new worker
for every video.

### WaitGroup

`sync.WaitGroup` is used to wait for workers to finish:

``` go
var wg sync.WaitGroup

wg.Add(1)

go worker(...)

wg.Wait()
```

Workers call:

``` go
defer wg.Done()
```

### Directional Channels

Receive-only channels:

``` go
jobs <-chan Video
```

Send-only channels:

``` go
results chan<- Video
```

These make the intended communication direction explicit.

### Channel Closing

A producer closes a channel after it has finished sending values:

``` go
close(jobs)
```

Consumers can process all remaining values and stop using:

``` go
for video := range jobs {
    // process video
}
```

## Pipeline Stages

### 1. Video Input

`main()` creates sample videos and sends them into the jobs channel.

``` go
videos := []Video{
    {1, "movie1.mp4", "1080p", 120},
    {2, "movie2.mp4", "720p", 90},
    {3, "movie3.mp4", "4K", 150},
}
```

### 2. Transcoding

Three transcoder workers consume jobs concurrently.

``` text
Jobs Channel
     |
     +----> Transcoder 1
     |
     +----> Transcoder 2
     |
     +----> Transcoder 3
```

Transcoding is simulated with:

``` go
time.Sleep(2 * time.Second)
```

After processing, a worker sends the video to the results channel:

``` go
results <- video
```

### 3. Thumbnail Generation

Processed videos are transferred from the results channel to the
thumbnail jobs channel.

``` text
Results Channel
      |
      v
Thumbnail Jobs Channel
      |
      +----> Thumbnail Worker 1
      |
      +----> Thumbnail Worker 2
```

Thumbnail generation is simulated using:

``` go
time.Sleep(1 * time.Second)
```

After generation, the video is sent to the notifications channel.

### 4. Notification

Two notification workers consume videos from the notifications channel.

Notification sending is simulated using:

``` go
time.Sleep(500 * time.Millisecond)
```

After notification is sent, the worker sends the video to the completed
channel:

``` go
completed <- video
```

### 5. Final Summary

The completed channel is collected and a final processing summary is
printed.

Example:

``` text
======================================
       VIDEO PROCESSING SUMMARY
======================================
Total Videos      : 5
Successfully Done : 5
Failed            : 0

movie1.mp4 → Completed
movie2.mp4 → Completed
movie3.mp4 → Completed
movie4.mp4 → Completed
movie5.mp4 → Completed

======================================
      ALL PROCESSING COMPLETED
======================================
```

## Project Structure

``` text
video-pipeline/
|
├── go.mod
├── main.go
└── README.md
```

The use case can initially remain in `main.go`. It can be split into
multiple packages later if needed.

## Running the Application

### Prerequisites

Install Go and verify:

``` bash
go version
```

### Initialize

``` bash
go mod init video-pipeline
```

### Run

``` bash
go run .
```

## Example Output

Because the application uses concurrent goroutines, the exact ordering
can change between executions.

``` text
[Transcoder 1] Processing movie1.mp4
[Transcoder 2] Processing movie2.mp4
[Transcoder 3] Processing movie3.mp4

[Transcoder 1] Finished movie1.mp4
[Thumbnail 1] Generating thumbnail for movie1.mp4

[Transcoder 2] Finished movie2.mp4
[Thumbnail 2] Generating thumbnail for movie2.mp4

[Notification 1] Sending notification for movie1.mp4
[Notification 2] Sending notification for movie2.mp4

[Notification 1] Notification sent for movie1.mp4

======================================
       VIDEO PROCESSING SUMMARY
======================================
Total Videos      : 5
Successfully Done : 5
Failed            : 0

movie1.mp4 → Completed
movie2.mp4 → Completed
movie3.mp4 → Completed
movie4.mp4 → Completed
movie5.mp4 → Completed
```

The non-deterministic ordering is expected because workers execute
concurrently.

## Why Goroutines and Channels?

A sequential implementation would look like:

``` text
Video 1 → Transcode → Thumbnail → Notification
Video 2 → Transcode → Thumbnail → Notification
Video 3 → Transcode → Thumbnail → Notification
```

The concurrent implementation allows independent work to overlap:

``` text
Time
 |
 +-- Transcoder Worker 1: Video 1
 |
 +-- Transcoder Worker 2: Video 2
 |
 +-- Transcoder Worker 3: Video 3
 |
 +-- Thumbnail Worker 1: Video 1
 |
 +-- Thumbnail Worker 2: Video 2
 |
 +-- Notification Worker: Video 1
 |
 +------------------------------> Time
```

This demonstrates how Go can be used for concurrent processing systems.

## Channel Flow

``` text
jobs
  |
  v
Transcoder Workers
  |
  v
results
  |
  v
Thumbnail Workers
  |
  v
notifications
  |
  v
Notification Workers
  |
  v
completed
```

Each stage has a clear responsibility and communicates with the next
stage through channels.

## Synchronization and Shutdown

The application uses `WaitGroup` objects to coordinate worker
completion.

The lifecycle is:

``` text
Start Workers
     |
     v
Send Jobs
     |
     v
Close Jobs Channel
     |
     v
Wait for Transcoder Workers
     |
     v
Close Results Channel
     |
     v
Wait for Thumbnail Workers
     |
     v
Close Notifications Channel
     |
     v
Wait for Notification Workers
     |
     v
Close Completed Channel
     |
     v
Print Summary
```

The ordering of channel closure matters because a channel should only be
closed after its producers have finished sending values.

## Limitations

This is a **concurrency demonstration/use case**, not a production
video-processing system.

The following operations are simulated:

-   Video transcoding
-   Thumbnail generation
-   Notification sending

For example:

``` go
time.Sleep(2 * time.Second)
```

represents the time that a real transcoding operation might consume.

## Summary

This project demonstrates a concurrent video-processing pipeline in Go
using:

-   **Goroutines** for concurrent execution
-   **Channels** for communication
-   **Worker pools** for controlled concurrency
-   **WaitGroups** for synchronization
-   **Pipeline stages** for separating responsibilities
-   **Channel closing** for clean stage termination

The main objective is to demonstrate how goroutines and channels can be
combined to solve a realistic concurrent processing problem.
