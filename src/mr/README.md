https://pdos.csail.mit.edu/6.824/labs/lab-mr.html


Coordinator (1 process)
- Dispatch task (filename(s)?)
- Monitor the worker. if not hear back, assign the task to another


Worker (N processes)
- ask for task from coordinator
- filename -> Map -> Reduce -> Intermediate output (file(s))
- 

Progress:
1. Finished communication by sending over the filename from coordinator to worker. Tested by start coordinator, and then call worker multiple times.
2. 