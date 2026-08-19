# Concurrent Video Processing Pipeline in Go

## Overview

This use case demonstrates **Go concurrency using goroutines and
channels** through a simulated video-processing pipeline.

Multiple videos are processed concurrently through three stages: **video
transcoding, thumbnail generation, and user notification**. The goal is
to demonstrate how goroutines, channels, worker pools, and
synchronization can be used to create a simple concurrent workflow.

## Use Case

In a video platform, multiple uploaded videos may need to be processed
at the same time. Processing every video sequentially can increase the
overall waiting time.

This implementation uses multiple workers so that different videos and
processing stages can run concurrently.

## Architecture

``` text
Video Uploads
     |
     v
Jobs Channel
     |
     v
Transcoder Workers
     |
     v
Results Channel
     |
     v
Thumbnail Workers
     |
     v
Notification Channel
     |
     v
Notification Workers
     |
     v
Completed
```

## Go Concepts Used

-   **Goroutines** --- execute workers concurrently.
-   **Channels** --- communicate between processing stages.
-   **Worker Pools** --- control concurrent processing.
-   **WaitGroups** --- synchronize worker completion.
-   **Channel Closing** --- signal completion between stages.

## Processing Flow

A video first enters the transcoding stage. Once transcoding is
complete, it moves to thumbnail generation. After the thumbnail is
generated, the notification stage simulates notifying the user that
processing has completed.

Since the stages run concurrently, one video can be generating a
thumbnail while another video is still being transcoded.

## Worker Configuration

-   3 Transcoder Workers
-   2 Thumbnail Workers
-   2 Notification Workers

## Running

Make sure Go is installed and run:

``` bash
go run .
```

The console displays videos moving through the pipeline and shows a
final processing summary.

## Note

The transcoding, thumbnail generation, and notification operations are
**simulated**. The purpose of this use case is to demonstrate Go's
concurrency model rather than perform actual multimedia processing.

## Summary

This use case demonstrates a concurrent processing pipeline where
**goroutines perform independent work and channels connect the different
stages**.
