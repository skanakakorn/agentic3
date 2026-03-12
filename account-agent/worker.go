package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

const TaskQueue = "transfer-queue"

// StartWorker starts the Temporal worker
func StartWorker(mockData *MockData) error {
	c, err := client.Dial(client.Options{
		HostPort: "localhost:8233",
	})
	if err != nil {
		return err
	}

	w := worker.New(c, TaskQueue, worker.Options{})

	// Register workflow
	w.RegisterWorkflow(TransferWorkflow)

	// Register activities
	activities := NewActivities(mockData)
	w.RegisterActivity(activities.CheckBalanceActivity)
	w.RegisterActivity(activities.CheckLimitsActivity)
	w.RegisterActivity(activities.ExecuteTransferActivity)

	// Start worker in a goroutine
	go func() {
		err := w.Run(worker.InterruptCh())
		if err != nil {
			log.Printf("Worker stopped: %v", err)
		}
	}()

	log.Println("Temporal worker started on queue:", TaskQueue)
	return nil
}
