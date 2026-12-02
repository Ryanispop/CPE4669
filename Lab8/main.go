package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

var client = &http.Client{Timeout: time.Second}

// One document, append operations, and a single coordinator keep this lab small.
type Document struct {
	ID      string `json:"id"`
	Text    string `json:"text"`
	Version int    `json:"version"`
}

type Operation struct {
	ID         string `json:"id"`
	NodeID     int    `json:"node_id"` // Client that requested the edit.
	DocumentID string `json:"document_id"`
	Version    int    `json:"version"` // Assigned by the coordinator.
	Kind       string `json:"kind"`
	Text       string `json:"text"`
}

type Member struct {
	ID     int
	URL    string
	Online bool
}

type Coordinator struct {
	mu      sync.Mutex
	Doc     Document
	History []Operation
	Members []Member
}

func newCoordinator(n int) *Coordinator {
	c := &Coordinator{Doc: Document{ID: "doc1"}}
	for id := 1; id <= n; id++ {
		c.Members = append(c.Members, Member{id, fmt.Sprintf("http://localhost:%d", 8100+id), true})
	}
	return c
}

// HTTP plumbing is provided so you can focus on the distributed behavior.
func request(method, url string, input, output any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%s: %s", res.Status, message)
	}
	if output != nil {
		return json.NewDecoder(res.Body).Decode(output)
	}
	return nil
}

func apply(doc *Document, op Operation) error {
	if op.DocumentID != doc.ID {
		return errors.New("Wrong document ID")
	}
	if op.Kind != "append" {
		return errors.New("Wrong operation")
	}
	if op.Version <= doc.Version {
		return nil
	}

	if op.Version != doc.Version+1 {
		return errors.New("missing earlier operation")
	}

	doc.Text += op.Text
	doc.Version = op.Version
	return nil
}

func (c *Coordinator) Submit(nodeID int, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	nextVersion := c.Doc.Version + 1

	op := Operation{
		ID:         fmt.Sprintf("%s-%d", c.Doc.ID, nextVersion),
		NodeID:     nodeID,
		DocumentID: c.Doc.ID,
		Version:    nextVersion,
		Kind:       "append",
		Text:       text,
	}

	if err := apply(&c.Doc, op); err != nil {
		return err
	}
	c.History = append(c.History, op)
	//fmt.Printf("Operation %s from node %d: version %d, append %q\n",op.ID, op.NodeID, op.Version, op.Text)
	for i, member := range c.Members {
		if !member.Online {
			continue
		}

		err := request("POST", member.URL+"/op", op, nil)
		if err != nil {
			c.Members[i].Online = false
			fmt.Printf("Node %d delivery failed: %v\n", member.ID, err)
		}
	}

	return nil
}

func (c *Coordinator) DetectFailures() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, member := range c.Members {
		err := request("GET", member.URL+"/health", nil, nil)
		if err != nil {
			c.Members[i].Online = false
			fmt.Printf("Node %d is unreachable: %v\n", member.ID, err)
		} else {
			fmt.Printf("Node %d is reachable\n", member.ID)
		}
	}
	return nil
}

func (c *Coordinator) Recover(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for i, member := range c.Members {
		if member.ID != id {
			continue
		}

		c.Members[i].Online = false

		var doc Document
		if err := request("GET", member.URL+"/state", nil, &doc); err != nil {
			return err
		}

		if doc.ID != c.Doc.ID {
			return errors.New("wrong document ID")
		}
		if doc.Version > c.Doc.Version {
			return errors.New("replica is ahead of coordinator")
		}

		fmt.Printf("Node %d version: %d, coordinator version: %d\n",
			id, doc.Version, c.Doc.Version)

		for _, op := range c.History {
			if op.Version <= doc.Version {
				continue // This replica already has this edit.
			}

			if err := request("POST", member.URL+"/op", op, nil); err != nil {
				return err
			}

			fmt.Printf("Replayed version %d to node %d\n", op.Version, id)
		}

		var updated Document
		if err := request("GET", member.URL+"/state", nil, &updated); err != nil {
			return err
		}

		if updated != c.Doc {
			return errors.New("replica still differs after recovery")
		}

		c.Members[i].Online = true
		return nil

	}
	return fmt.Errorf("node %d not found", id)
}

func (c *Coordinator) Replace(oldID, newID int, newURL string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	oldIndex := -1

	for i, member := range c.Members {
		if member.ID == newID {
			return fmt.Errorf("node %d is already registered", newID)
		}

		if member.ID == oldID {
			oldIndex = i
		}
	}

	if oldIndex == -1 {
		return fmt.Errorf("node %d is not registered", oldID)
	}

	if err := request("POST", newURL+"/state", c.Doc, nil); err != nil {
		return err
	}

	var doc Document
	if err := request("GET", newURL+"/state", nil, &doc); err != nil {
		return err
	}

	if doc != c.Doc {
		return errors.New("replacement document does not match")
	}

	c.Members[oldIndex] = Member{
		ID:     newID,
		URL:    newURL,
		Online: true,
	}

	return nil
}

func (c *Coordinator) Verify() error {
	// Call after concurrent Submit goroutines have finished.
	for _, m := range c.Members {
		var doc Document
		if err := request("GET", m.URL+"/state", nil, &doc); err != nil {
			return fmt.Errorf("node %d: %w", m.ID, err)
		}
		if doc != c.Doc {
			return fmt.Errorf("node %d differs: got %+v, want %+v", m.ID, doc, c.Doc)
		}
	}
	fmt.Printf("PASS: all %d replicas match: %+v\n", len(c.Members), c.Doc)
	return nil
}

func (c *Coordinator) Reset() error {
	// Use only at experiment startup, before any client edits.
	for _, m := range c.Members {
		if err := request("POST", m.URL+"/state", c.Doc, nil); err != nil {
			return fmt.Errorf("start node %d first: %w", m.ID, err)
		}
	}
	return nil
}

func serveNode(id int) error {
	var mu sync.Mutex
	doc := Document{ID: "doc1"}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case "GET":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(doc)
		case "POST":
			var snapshot Document
			if err := json.NewDecoder(r.Body).Decode(&snapshot); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			doc = snapshot
			fmt.Fprintln(w, "ok")
		default:
			http.Error(w, "use GET or POST", 405)
		}
	})
	mux.HandleFunc("/op", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "use POST", 405)
			return
		}
		var op Operation
		if err := json.NewDecoder(r.Body).Decode(&op); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if err := apply(&doc, op); err != nil {
			http.Error(w, err.Error(), 409)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	address := fmt.Sprintf("localhost:%d", 8100+id)
	log.Printf("node %d listening on %s", id, address)
	return http.ListenAndServe(address, mux)
}

func pause(message string) {
	fmt.Println(message + " Then press Enter here.")
	fmt.Scanln()
}

func demo() error {
	c := newCoordinator(3)
	if err := c.Reset(); err != nil {
		return err
	}

	fmt.Println("Initial members:", c.Members)

	// 1. Normal edits and replication.
	if err := c.Submit(1, "Hello "); err != nil {
		return err
	}
	if err := c.Submit(2, "world"); err != nil {
		return err
	}
	if err := c.Verify(); err != nil {
		return err
	}

	// 2. Two clients submit edits concurrently.
	results := make(chan error, 2)

	go func() {
		results <- c.Submit(1, " A")
	}()
	go func() {
		results <- c.Submit(2, " B")
	}()

	// Wait for both goroutines and collect their errors.
	err1 := <-results
	err2 := <-results
	if err := errors.Join(err1, err2); err != nil {
		return err
	}

	if err := c.Verify(); err != nil {
		return err
	}

	// 3. Temporary failure.
	pause("Stop node 3 with Ctrl+C in its terminal")
	if err := c.DetectFailures(); err != nil {
		return err
	}
	if c.Members[2].Online {
		return errors.New("node 3 must be offline for this experiment")
	}

	if err := c.Submit(1, " while node 3 was down"); err != nil {
		return err
	}

	// Check the replicas that should still be available.
	for _, member := range c.Members {
		if member.ID == 3 {
			continue
		}

		var doc Document
		if err := request("GET", member.URL+"/state", nil, &doc); err != nil {
			return err
		}
		if doc != c.Doc {
			return fmt.Errorf("node %d missed the edit", member.ID)
		}
		fmt.Printf("Node %d while node 3 is down: %+v\n", member.ID, doc)
	}

	// 4. Recover the returning node.
	pause("Restart node 3 using ./lab8 -mode node -id 3")
	if err := c.Recover(3); err != nil {
		return err
	}
	if err := c.Verify(); err != nil {
		return err
	}

	// 5. Permanent failure and replacement.
	pause("Stop node 2 with Ctrl+C and start node 4 using ./lab8 -mode node -id 4")
	if err := c.DetectFailures(); err != nil {
		return err
	}
	if c.Members[1].Online {
		return errors.New("node 2 must be offline for this experiment")
	}

	if err := c.Submit(1, " after permanent failure"); err != nil {
		return err
	}
	if err := c.Replace(2, 4, "http://localhost:8104"); err != nil {
		return err
	}

	fmt.Println("Final members:", c.Members)
	return c.Verify()
}

func benchmark() error {
	const operations = 1000
	var baseline float64

	fmt.Println("Replicas,Seconds,EditsPerSecond,Speedup")

	for _, n := range []int{1, 2, 4} {
		c := newCoordinator(n)

		// Clear the documents before timing.
		if err := c.Reset(); err != nil {
			return err
		}

		start := time.Now()

		for i := 0; i < operations; i++ {
			if err := c.Submit(1, "x"); err != nil {
				return err
			}
		}

		seconds := time.Since(start).Seconds()

		// Verify correctness outside the timed section.
		if err := c.Verify(); err != nil {
			return err
		}
		if c.Doc.Version != operations ||
			len(c.Doc.Text) != operations {
			return errors.New("unexpected final document")
		}

		if n == 1 {
			baseline = seconds
		}

		throughput := float64(operations) / seconds
		speedup := baseline / seconds

		fmt.Printf("%d,%.6f,%.2f,%.2f\n",
			n, seconds, throughput, speedup)
	}

	return nil
}

func main() {
	mode := flag.String("mode", "demo", "node, demo, or bench")
	id := flag.Int("id", 1, "node ID; port is 8100 + ID")
	flag.Parse()
	var err error
	switch *mode {
	case "node":
		err = serveNode(*id)
	case "demo":
		err = demo()
	case "bench":
		err = benchmark()
	default:
		err = fmt.Errorf("unknown mode %q", *mode)
	}
	if err != nil {
		log.Fatal(err)
	}
}
