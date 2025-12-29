# cube-orchestrator

State transitions of a task

| Current State  | Event | Next State |
| ---  | --- | --- |
| Pending  | ScheduleEvent  | Scheduled  | 
| Pending  | ScheduleEvent  | Failed  | 
| Scheduled  | StartTask  | Running  | 
| Scheduled  | StartTask  | Failed  | 
| Running  | StopTask  | Completed  | 
