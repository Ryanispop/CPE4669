Distributed Document Coordination
Implement a simplified distributed collaborative-document system.

Several nodes/clients should be able to make updates to the same logical document.

Possible operations include:

Insert
Delete
Replace
Append
Every operation should contain information such as:

Operation ID
Node ID
Document ID
Version/Timestamp
Operation
Required Distributed Features
Your implementation should demonstrate:

Membership.
Document replication.
Update propagation.
Coordination of concurrent edits.
Conflict handling.
Failure detection.
Recovery.
You may use an approach such as:

Version numbers.
Logical clocks.
Vector clocks.
Operational Transformation.
A simplified CRDT.
Explain your choice.

Failure Experiment
Replicate the document on multiple nodes.
Disconnect one node.
Continue editing the document on the other nodes.
Reconnect the failed node.
Detect that its document is stale.
Synchronize the missed updates.
Verify that all replicas eventually contain the same document.
Also simulate a permanently failed replica and create a replacement replica on another node.

Performance Evaluation
Every group must include a performance study.

At minimum, compare:

Sequential / Single Node
2 Nodes
4 Nodes
OR
Group Project — Docker Containers and Kubernetes Cluster Management
This project may be completed in groups of 2–4 students.

The objective of this assignment is to gain hands-on experience with containerization using Docker and distributed application management using Kubernetes.

You will first package a distributed application into Docker containers and then use Kubernetes as the cluster manager to deploy, scale, monitor, and recover the application.

Project Overview
Create a small distributed application composed of multiple containerized services.

Your system must include at least:

One client or front-end service.

One application/worker service.

One data or state service.

Multiple replicas of at least one service.

Possible applications include:

Distributed key-value store.

Web service with multiple workers.

Distributed task processing.

Word-count or text-processing service.

Matrix computation service.

Simple microservice application.

Distributed file-processing system.

You may reuse or adapt code from a previous project, but the focus of this assignment is on Docker and Kubernetes management.

Part 1 — Docker
Containerize each component of your application.

Requirements
Each service must have its own Dockerfile.

Your Docker implementation should demonstrate:

Building Docker images.

Starting containers.

Exposing ports.

Container-to-container communication.

Environment variables or configuration files.

Persistent storage when appropriate.

Logs for debugging and monitoring.

Your application should be runnable locally using Docker before moving to Kubernetes.

You may use Docker Compose for the initial multi-container deployment.

Demonstration
Show that:

All containers start correctly.

Services can communicate with each other.

A client can send a request.

The request is processed successfully.

The result is returned correctly.

Part 2 — Kubernetes Deployment
Deploy the same application using Kubernetes as the cluster manager.

You may use a local Kubernetes environment such as:

Minikube

Kind

Docker Desktop Kubernetes

A university or cloud Kubernetes cluster

Your Kubernetes configuration must include appropriate YAML files.

At minimum, use:

Deployment

Service

Also use the following where appropriate:

ConfigMap

Secret

PersistentVolume

PersistentVolumeClaim

Part 3 — Replication and Scaling
Configure Kubernetes to run multiple replicas of at least one application component.

For example:

Client
   |
   v
Kubernetes Service
   |
   +--------+--------+--------+
   |        |        |        |
 Worker 1 Worker 2 Worker 3 Worker 4
Start with 1 replica and then experiment with:

1 replica

2 replicas

4 replicas

Demonstrate that Kubernetes distributes requests among the available replicas.

Record the execution time or throughput for each configuration.

Your report should include a table similar to:

Number of Replicas	Execution Time	Requests/sec	Correct Result?
1			Yes
2			Yes
4			Yes
Explain whether adding replicas improves performance and why.

Part 4 — Kubernetes Service Discovery
Your containers should not depend on manually configured IP addresses.

Use Kubernetes Services and DNS-based service discovery so components can locate one another.

For example:

client
   |
   v
worker-service
   |
   v
worker pods
Explain:

How your services discover one another.

How Kubernetes assigns network addresses.

Why using a Service is preferable to directly using Pod IP addresses.

Part 5 — Load Balancing
Configure Kubernetes so requests can be sent to multiple replicas of your application.

Demonstrate:

Multiple Pod replicas running.

Requests reaching different replicas.

The system continuing to operate when one replica becomes unavailable.

Your application output should make it possible to identify which Pod handled a request.

For example:

Request 1 processed by worker-7fd8c9b4-p1
Request 2 processed by worker-7fd8c9b4-p2
Request 3 processed by worker-7fd8c9b4-p3
Part 6 — Failure Detection and Recovery
Failure recovery is a major requirement of this project.

Simulate a Pod failure by manually terminating one running Pod.

For example:

kubectl delete pod <pod-name>
Observe what Kubernetes does.

Your demonstration should show:

Several application Pods are running.

One Pod is terminated.

Kubernetes detects that the desired number of replicas is no longer available.

Kubernetes automatically creates a replacement Pod.

The application continues to operate.

Record:

Time the Pod was terminated.

Time Kubernetes detected the failure.

Time the replacement Pod became ready.

Whether requests failed during recovery.

Explain why the Pod is automatically recreated.

Part 7 — Health Checks
Add Kubernetes health checks to your application.

Implement:

Liveness Probe

Readiness Probe

Explain the difference between them.

Demonstrate what happens when:

The application is running but unable to process requests.

The application becomes unhealthy.

Kubernetes removes an unhealthy Pod from service.

Kubernetes restarts a failed application when necessary.

Part 8 — Rolling Updates
Create at least two versions of your application.

For example:

Version 1:
"Hello from Distributed Application v1"

Version 2:
"Hello from Distributed Application v2"
Deploy Version 1 and verify that it is running.

Then update your Kubernetes Deployment to Version 2.

Demonstrate a rolling update in which Kubernetes gradually replaces the old Pods with the new version.

Your report should explain:

What happens to existing Pods.

How Kubernetes maintains application availability during the update.

How many old and new Pods exist during the transition.

Part 9 — Rollback
After deploying Version 2, demonstrate a Kubernetes rollback.

For example, intentionally deploy an incorrect or broken version.

Then use Kubernetes to return to the previous working deployment.

Document:

The failed version.

How the problem was detected.

The rollback command or procedure.

The final working version.

Part 10 — Resource Management
Configure CPU and memory settings for at least one Deployment.

Specify:

Resource requests.

Resource limits.

For example:

resources:
  requests:
    memory: "128Mi"
    cpu: "250m"
  limits:
    memory: "256Mi"
    cpu: "500m"
Explain:

The difference between a resource request and a resource limit.

What happens when a container exceeds its memory limit.

Why resource management is important in a shared Kubernetes cluster.

Part 11 — Autoscaling
Implement Kubernetes autoscaling if supported by your environment.

Use a Horizontal Pod Autoscaler (HPA) or a simplified scaling experiment.

Generate enough workload to cause your application to require additional resources.

Demonstrate the number of Pods changing, for example:

Initial state:
2 Pods

High workload:
5 Pods

Workload decreases:
2 Pods
Explain:

What metric causes scaling.

Minimum number of replicas.

Maximum number of replicas.

How quickly Kubernetes responds to changing load.

If HPA is not supported by your environment, manually scale the Deployment and explain how an HPA would automate the same process.

Part 12 — Persistent Storage
If your application maintains data, use Kubernetes persistent storage.

Demonstrate that:

The application writes data.

The Pod storing the data is terminated.

Kubernetes creates a replacement Pod.

The data remains available after the restart.

Explain the purpose of:

Persistent Volumes.

Persistent Volume Claims.

Container-local storage.

If your application is completely stateless, you may instead explain where persistent storage would be required in a production version.

Part 13 — Performance Experiment
Perform a simple performance evaluation.

Run the same workload using:

Docker without Kubernetes.

Kubernetes with 1 replica.

Kubernetes with 2 replicas.

Kubernetes with 4 replicas.

Record execution time, throughput, or requests per second.

Example:

Configuration	Replicas	Time	Throughput	Speedup
Docker	1			1.00
Kubernetes	1			
Kubernetes	2			
Kubernetes	4			
Calculate:

[
Speedup = \frac{T_{baseline}}{T_{configuration}}
]

Discuss why Kubernetes may introduce overhead and when additional replicas improve application performance.

Required Kubernetes Questions
Answer the following questions in your report:

What is a Docker container?

What is the difference between a container and a virtual machine?

What is a Kubernetes Pod?

What is a Kubernetes Deployment?

What is a Kubernetes Service?

What is the difference between a Pod and a container?

Why should applications normally communicate through Services instead of Pod IP addresses?

How does Kubernetes detect and recover from Pod failures?

What is the difference between a liveness probe and a readiness probe?

What is the purpose of replication in Kubernetes?

What is a rolling update?

What is a rollback?

What are resource requests and limits?

What is horizontal autoscaling?

What happens to data stored inside a container when the Pod is permanently removed?

Required Demonstration
During lab, demonstrate the following:

Build the Docker images.

Run the application using Docker.

Deploy the application to Kubernetes.

Show all running Pods.

Show Kubernetes Services.

Send requests to the application.

Scale from 1 to 2 to 4 replicas.

Demonstrate requests reaching multiple Pods.

Terminate a Pod manually.

Show Kubernetes automatically replacing it.

Demonstrate liveness/readiness checks.

Perform a rolling update.

Perform a rollback.

Demonstrate persistent storage or explain why the application is stateless.

Show your performance results.

Submission Requirements
Submit one ZIP file containing:

All application source code.

All Dockerfile files.

docker-compose.yml, if used.

All Kubernetes YAML configuration files.

Any scripts used to deploy or test the application.

A README.

Your final PDF report.

README
The README must include clear instructions for:

Building Docker images.

Running the system using Docker.

Starting your Kubernetes environment.

Deploying the application.

Checking Pods and Services.

Scaling the Deployment.

Generating test traffic.

Simulating a failure.

Performing an update.

Performing a rollback.

Removing the application from Kubernetes.

PDF Report
Your report must contain:

Group members and individual contributions.

Application architecture.

Docker design.

Kubernetes architecture.

Explanation of Deployments, Pods, and Services.

Replication and load-balancing design.

Failure-detection and recovery results.

Health-check design.

Scaling experiment.

Rolling-update and rollback experiment.

Persistent-storage design, if applicable.

Resource requests and limits.

Performance tables.

Discussion of scalability and overhead.

Answers to the required Kubernetes questions.

Screenshots showing the application running.

Your final system should demonstrate that Kubernetes can deploy, manage, scale, monitor, and automatically recover a distributed containerized application.