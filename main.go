package main

import (
	"fmt"
	"sync"
	"time"
)

type Video struct {
	ID       int
	Name     string
	Quality  string
	Duration int
}

func transcoderWorker(
	id int,
	jobs <-chan Video,
	results chan<- Video,
	wg *sync.WaitGroup,
) {

	defer wg.Done()

	for video := range jobs {

		fmt.Printf("Transcoder %d Processing %s\n", id, video.Name)

		time.Sleep(2 * time.Second)

		fmt.Printf("Transcoder %d Finished %s\n", id, video.Name)

		results <- video
	}
}

func thumbnailWorker(
	id int,
	jobs <-chan Video,
	notifications chan<- Video,
	wg *sync.WaitGroup,
) {

	defer wg.Done()

	for video := range jobs {

		fmt.Printf("Thumbnail %d Generating thumbnail for %s\n", id, video.Name)

		// Simulate thumbnail generation
		time.Sleep(1 * time.Second)

		fmt.Printf("Thumbnail %d Finished %s\n", id, video.Name)

		notifications <- video
	}
}

func notificationWorker(
	id int,
	notifications <-chan Video,
	completed chan<- Video,
	wg *sync.WaitGroup,
) {

	defer wg.Done()

	for video := range notifications {

		fmt.Printf("Notification %d Sending notification for %s\n", id, video.Name)

		// Simulate notification sending
		time.Sleep(500 * time.Millisecond)

		fmt.Printf(
			"Notification %d Notification sent for %s\n", id, video.Name)

		completed <- video
	}
}

func main() {

	videos := []Video{
		{1, "movie1.mp4", "1080p", 120},
		{2, "movie2.mp4", "720p", 90},
		{3, "movie3.mp4", "4K", 150},
		{4, "movie4.mp4", "1080p", 110},
		{5, "movie5.mp4", "720p", 80},
	}

	jobs := make(chan Video)
	results := make(chan Video)
	thumbnailJobs := make(chan Video)
	notifications := make(chan Video)
	completed := make(chan Video)

	var transcoderWG sync.WaitGroup //transcoder workers

	for i := 1; i <= 3; i++ {

		transcoderWG.Add(1)

		go transcoderWorker(
			i,
			jobs,
			results,
			&transcoderWG,
		)
	}

	var thumbnailWG sync.WaitGroup //thumbnail workers

	for i := 1; i <= 2; i++ {

		thumbnailWG.Add(1)

		go thumbnailWorker(
			i,
			thumbnailJobs,
			notifications,
			&thumbnailWG,
		)
	}

	var notificationWG sync.WaitGroup //notification workers

	for i := 1; i <= 2; i++ {

		notificationWG.Add(1)

		go notificationWorker(
			i,
			notifications,
			completed,
			&notificationWG,
		)
	}

	go func() { //sending transcoded videos to thumbnail jobs

		for video := range results {

			thumbnailJobs <- video
		}

		close(thumbnailJobs)

	}()

	completedResults := make(chan []Video, 1) //channel to store final results

	go func() { //collecting completed videos

		var videos []Video

		for video := range completed {

			videos = append(videos, video)
		}

		completedResults <- videos

	}()

	for _, video := range videos { //sending jobs to transcoder workers

		jobs <- video
	}

	close(jobs)

	transcoderWG.Wait()

	close(results)

	thumbnailWG.Wait()

	close(notifications)

	notificationWG.Wait()

	close(completed)

	completedVideos := <-completedResults //final results will be saved in this channel

	//summary of the full usecase
	fmt.Println()

	fmt.Println("Total Videos :", len(videos))

	fmt.Println("Successfully Done :", len(completedVideos))

	fmt.Println("Failed :", len(videos)-len(completedVideos))

	fmt.Println()

	for _, video := range completedVideos {

		fmt.Printf(
			"%s → Completed\n",
			video.Name,
		)
	}

}
