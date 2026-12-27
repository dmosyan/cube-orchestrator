# Cube Orchestrator application logic

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| [Entry point](../main.go) | Runs the local container lifecycle demo. It also defines a queue polling helper that checks for work every 10 seconds. |
| [Worker](../worker/worker.go) | Holds a FIFO task queue and an in-memory map keyed by task UUID. It validates state transitions and dispatches queued work to the Docker adapter. |
| [Task](../task/task.go) | Defines tasks, task events, Docker configuration, and operation results. The Docker adapter implements container startup, log streaming, and cleanup. |
| [Manager](../manager/manager.go) | Defines data structures for pending work, task history, event history, and worker assignments. Its methods currently log placeholder messages. |
| [Scheduler](../scheduler/scheduler.go) | Defines an interface for selecting candidate nodes, scoring them, and picking a node. |
| [Node](../node/node.go) | Describes a node's identity, role, resource capacity, allocations, and task count. |

The current `main()` calls the worker directly. The HTTP server, polling helper, manager, and scheduler are outside the demo execution path. Task records last for the life of the worker process.

## Task execution

1. `main()` creates a worker and queues a `Scheduled` task with a new UUID, the name `test-container-1`, and the image `strm/helloworld-http`.
2. `Worker.RunTask()` dequeues a task and looks up its UUID in the worker's map. On first sight, it stores the incoming task as the initial record. It compares the stored state with the queued state before dispatching. This is why the first demo task uses the allowed `Scheduled → Scheduled` transition.
3. For a `Scheduled` task, `Worker.StartTask()` records the start time and calls the Docker adapter. The adapter pulls the image, creates the container with the task's configuration, starts it, and follows its standard output and error in a goroutine when logs are available. On success, the worker stores the container ID and the `Running` state. A Docker startup error is returned and the task is stored as `Failed`.
4. The demo saves the returned container ID, waits 30 seconds, and queues the task again with the same UUID and `Completed` state. `Worker.StopTask()` asks Docker to stop and remove the container using the ID on the queued task.
5. The stop path records a finish time and stores `Completed` even when Docker returns an error. Check the returned `DockerResult.Error` to determine whether Docker cleanup succeeded. The demo panics on a start or stop error.

## State validation

The [state transition table](../task/state_transition.go) defines the allowed destinations for each stored state.

| Stored state | Allowed queued states |
| --- | --- |
| `Pending` | `Scheduled` |
| `Scheduled` | `Scheduled`, `Running`, `Failed` |
| `Running` | `Running`, `Completed`, `Failed` |
| `Completed` | None |
| `Failed` | None |

The worker dispatches only requests for `Scheduled` and `Completed`. Other destinations can pass state validation and still return an error at dispatch. `Worker.StartTask()` records `Running` or `Failed` as a result of executing the Docker operation.

## Worker HTTP API

[`Api.Start()`](../worker/api.go) sets up the Chi router and listens on the configured address and port. The [handlers](../worker/handlers.go) expose the following routes when the server starts.

| Method | Route | Behavior |
| --- | --- | --- |
| GET | `/tasks` | Returns HTTP 200 and a JSON array of task records in the worker's map. A newly queued task becomes visible once the worker processes it. |
| POST | `/tasks` | Decodes a JSON `task.TaskEvent`, queues its task, and returns HTTP 201 with the queued task as JSON. Invalid JSON, including unknown fields, returns HTTP 400. |
| DELETE | `/tasks/{taskID}` | Looks up the UUID and queues a copy of the stored task with state `Completed`. Returns HTTP 204 after queueing, HTTP 400 for an invalid UUID, or HTTP 404 for a UUID absent from the map. |
| GET | `/stats` | Returns HTTP 200 and worker metrics |

For POST, the task's own ID takes precedence over the event ID. If both are empty, the handler generates a UUID. A non-`Pending` event state overrides the nested task state. A task that is still `Pending` after this step is queued as `Scheduled`.

POST and DELETE return after queueing. A caller must arrange for the worker to process the queue for either request to reach Docker. The worker's queue and map have no synchronization, so concurrent HTTP handlers and queue processing can race.
