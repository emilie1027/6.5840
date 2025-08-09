package mr

import (
	"log"
	"net"
	"net/http"
	"net/rpc"
	"os"
	"sync"
	"time"
)

type Coordinator struct {
	// Your definitions here.
	NotStarted map[string]bool
	Pending    map[string]time.Time
	Finished   map[string]time.Time

	mu sync.Mutex
}

// Your code here -- RPC handlers for the worker to call.

// an example RPC handler.
//
// the RPC argument and reply types are defined in rpc.go.
func (c *Coordinator) Example(args *ExampleArgs, reply *ExampleReply) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.NotStarted) != 0 {
		for key := range c.NotStarted {
			reply.Filename = key
			break
		}
		file := reply.Filename
		c.Pending[file] = time.Now()
		delete(c.NotStarted, file)
	}
	if len(c.Pending) != 0 {
		// check the timestamp, and decide whether to give it out
	}
	return nil
}

// start a thread that listens for RPCs from worker.go
func (c *Coordinator) server() {
	rpc.Register(c)
	rpc.HandleHTTP()
	//l, e := net.Listen("tcp", ":1234")
	sockname := coordinatorSock()
	os.Remove(sockname)
	l, e := net.Listen("unix", sockname)
	if e != nil {
		log.Fatal("listen error:", e)
	}
	go http.Serve(l, nil)
}

// main/mrcoordinator.go calls Done() periodically to find out
// if the entire job has finished.
func (c *Coordinator) Done() bool {
	ret := false

	// Your code here.

	return ret
}

// create a Coordinator.
// main/mrcoordinator.go calls this function.
// nReduce is the number of reduce tasks to use.
func MakeCoordinator(files []string, nReduce int) *Coordinator {
	c := Coordinator{}

	// store all the files as yet-unstarted task
	c.NotStarted = make(map[string]bool)
	c.Pending = make(map[string]time.Time)
	c.Finished = make(map[string]time.Time)
	for i := range files {
		c.NotStarted[files[i]] = false
	}

	// Your code here.

	c.server()
	return &c
}
