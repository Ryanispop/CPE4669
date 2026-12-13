# Lab 9

Partners: Karina Lee and Winnie Trinh

For this lab, we changed the MNIST example so it can try multiple training configurations at the same time. The original notebook runs each one in order. Our version uses two worker processes on the same computer.

## How it works

`digitsWithHPO.py` trains one model. `distributed_hpo.py` uses Python's `ProcessPoolExecutor` to assign configurations to two workers. Each worker runs the training script and reads its accuracy from the output. When a worker finishes, it can start the next configuration while the other worker is still running.

After all the trials finish, the program prints the total time and the configuration with the highest accuracy.

We also changed the optimizer from Adam to SGD because the original code accepted learning rate and momentum but did not actually use them.

## Setup and running

Run these commands from the `Lab9` folder:

```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install tensorflow shortuuid
mkdir -p modelSaved
python distributed_hpo.py
```

On our Ubuntu setup, we had to install the venv package first:

```bash
sudo apt install python3.14-venv
```

MNIST downloads automatically on the first run. For later runs, activate the environment and run the program:

```bash
source .venv/bin/activate
python distributed_hpo.py
```

## Testing

We tested with three short configurations. The values are `(epochs, learning_rate, momentum)`:

```python
configs = [
    (2, 0.1, 0.2),
    (2, 0.01, 0.2),
    (2, 0.001, 0.2),
]
```

Our output was:

```text
Starting trial: (2, 0.1, 0.2)
Starting trial: (2, 0.01, 0.2)
Finished trial: (2, 0.01, 0.2), accuracy=0.9157
Starting trial: (2, 0.001, 0.2)
Finished trial: (2, 0.1, 0.2), accuracy=0.9791
Finished trial: (2, 0.001, 0.2), accuracy=0.7912
Completed 3 trials
Elapsed time: 72.85 seconds
Best configuration: (2, 0.1, 0.2)
Best accuracy: 0.9791
```

Both workers started before either finished. The worker running the second trial then picked up the third trial while the first was still training. This shows that the jobs run concurrently and workers get reused.

The best accuracy in this run was 97.91%, and the total time was 72.85 seconds. Results can vary between runs. We have not measured speedup against a sequential run.

The current code uses the three test configurations above. To run the original eight trials, replace `configs` with:

```python
configs = [
    (10, 0.1, 0.2),
    (200, 0.01, 0.2),
    (20, 0.001, 0.2),
    (5, 0.1, 0.2),
    (10, 0.02, 0.2),
    (10, 0.01, 0.2),
    (30, 0.1, 0.2),
    (40, 0.1, 0.2),
]
```

## Extra credit

Early stopping and recovery from killed processes are not implemented. Workers take another job after their current trial finishes normally.
