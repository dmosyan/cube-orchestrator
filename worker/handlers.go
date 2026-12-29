package worker

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/dmosyan/cube-orchestrator/task"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (a *Api) StartTaskHandler(w http.ResponseWriter, r *http.Request) {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()

	te := task.TaskEvent{}
	err := d.Decode(&te)
	if err != nil {
		msg := fmt.Sprintf("Error unmarshalling body: %v\n", err)
		log.Print(msg)
		w.WriteHeader(400)
		e := ErrResponse{
			HttpStatusCode: 400,
			Message:        msg,
		}

		json.NewEncoder(w).Encode(e)
		return
	}

	taskToQueue := te.Task
	if taskToQueue.ID == uuid.Nil {
		if te.ID != uuid.Nil {
			taskToQueue.ID = te.ID
		} else {
			taskToQueue.ID = uuid.New()
		}
	}
	if te.State != task.Pending {
		taskToQueue.State = te.State
	}
	if taskToQueue.State == task.Pending {
		taskToQueue.State = task.Scheduled
	}
	if taskToQueue.State != task.Scheduled {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrResponse{
			HttpStatusCode: http.StatusBadRequest,
			Message:        fmt.Sprintf("Cannot start a task with state %d. Use Scheduled (%d).", taskToQueue.State, task.Scheduled),
		})
		return
	}

	a.Worker.AddTask(taskToQueue)
	log.Printf("Added task %v\n", taskToQueue.ID)
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(taskToQueue)
}

func (a *Api) GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(a.Worker.GetTasks())
}

func (a *Api) StopTaskHandler(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	if taskID == "" {
		log.Printf("No taskID passed in request.\n")
		w.WriteHeader(400)
		return
	}

	tID, err := uuid.Parse(taskID)
	if err != nil {
		log.Printf("Invalid taskID %q: %v\n", taskID, err)
		w.WriteHeader(400)
		return
	}

	_, ok := a.Worker.Db[tID]
	if !ok {
		log.Printf("No task with ID %v found", tID)
		w.WriteHeader(404)
		return
	}

	taskToStop := a.Worker.Db[tID]
	// Make a copy to avoid modifying the task in the datastore.
	taskCopy := *taskToStop
	taskCopy.State = task.Completed
	a.Worker.AddTask(taskCopy)

	log.Printf("Added task %v to stop container %v\n", taskToStop, taskToStop.ContainerId)
	w.WriteHeader(204)
}

func (a *Api) GetStatsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(a.Worker.GetStats())
}
