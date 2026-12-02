# Lab 8 Distributed Document Coordination

A Go program that replicates one document across separate local node processes. A coordinator orders append operations using version numbers. The demo shows concurrent edits, failure detection, recovery, and replacement of a permanently failed replica.

## Requirements

- Go 1.22 or newer.
- Four terminal windows or tabs.
- Available local ports 8101 through 8104.

All commands below run from the `Lab8` directory. No external Go packages are required.

## Build

```bash
go build -o lab8 .
```

Rebuild after changing the source. Stop and restart any running nodes to use the new binary.

## Start the nodes

Run one node in each of three terminals. Leave them running.

Terminal 1:

```bash
./lab8 -mode node -id 1
```

Terminal 2:

```bash
./lab8 -mode node -id 2
```

Terminal 3:

```bash
./lab8 -mode node -id 3
```

A node listens on localhost at port `8100 + ID`. For example, node 1 uses port 8101.

## Run the demonstration

In terminal 4:

```bash
./lab8 -mode demo
```

The demo resets nodes 1, 2, and 3 to an empty document, then checks normal replication and two concurrent client edits. Either `Hello world A B` or `Hello world B A` is valid, provided every replica matches.

Follow the prompts in this order:

1. When asked to stop node 3, press Ctrl+C in terminal 3. Return to terminal 4 and press Enter. The demo detects the failure and continues editing on nodes 1 and 2.
2. When asked to restart node 3, run `./lab8 -mode node -id 3` in terminal 3. Wait for its listening message, then press Enter in terminal 4. The demo detects its older version, replays missed operations, and verifies all three documents.
3. When asked to replace node 2, press Ctrl+C in terminal 2. In that same terminal, run `./lab8 -mode node -id 4`. Wait for its listening message, then press Enter in terminal 4. Leave node 2 stopped. The demo copies the document to node 4 and updates membership.

The final membership should contain nodes 1, 4, and 3. The final verification should report:

```text
PASS: all 3 replicas match: {... Version:6}
```

Save the actual terminal output or screenshots for the report. To repeat the demo, stop node 4 and start node 2 again so nodes 1, 2, and 3 are available.

## Run the benchmark

Start all four nodes before benchmarking. After the demo, nodes 1, 3, and 4 are still running. Open another terminal and restart node 2:

```bash
./lab8 -mode node -id 2
```

In the coordinator terminal, run:

```bash
./lab8 -mode bench
```

The benchmark runs 1,000 sequential appends of `x` with 1, 2, and 4 replicas. Each configuration resets its participating documents before timing and verifies them afterward. Each final document must have 1,000 characters and version 1000. Run the demo and benchmark separately because both reset document state.

Output includes correctness checks and three numeric rows under:

```text
Replicas,Seconds,EditsPerSecond,Speedup
```

- Seconds measures the edit loop, excluding reset and final verification.
- Edits per second is `1000 / seconds`.
- Speedup is `single replica time / configuration time`.

Replica counts exclude the coordinator, which runs in every configuration. All processes run on one computer. Each edit is sent to replicas sequentially, so additional replicas can reduce throughput. Keep per-operation logging disabled in Submit when collecting timings.

To save benchmark output:

```bash
./lab8 -mode bench > benchmark-results.txt 2>&1
```

## Stop the system

Press Ctrl+C in each running node terminal. Documents and coordinator history are stored in memory. Restarted replicas begin empty and require synchronization from the running coordinator. The implementation assumes the coordinator remains available throughout the experiment.

## Troubleshooting

- `connection refused`: start the requested node and wait for its listening message before continuing. This error is expected for the node intentionally stopped during the demo.
- `address already in use`: that node's port already has a process listening. Use the existing node or stop it before starting another copy.
- Replica mismatch: stop other demo or benchmark runs, confirm the required nodes are running, and restart the experiment from the beginning.
