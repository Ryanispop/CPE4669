import subprocess
import sys
import time
from concurrent.futures import ProcessPoolExecutor


def run_trial(config):
    epochs, learning_rate, momentum = config
    print(f"Starting trial: {config}", flush=True)

    completed = subprocess.run(
        [
            sys.executable,
            "digitsWithHPO.py",
            "-t", "hyperband",
            "-ep", str(epochs),
            "-lr", str(learning_rate),
            "-mo", str(momentum),
        ],
        check=True,
        capture_output=True,
        text=True,
    )

    accuracy = None

    for line in completed.stdout.splitlines():
        if line.startswith("Test Accuracy:"):
            accuracy = float(line.split(":", 1)[1].strip())

    if accuracy is None:
        raise RuntimeError(
            f"Trial {config} did not report accuracy:\n{completed.stdout}"
        )

    print(f"Finished trial: {config}, accuracy={accuracy:.4f}", flush=True)
    return config, accuracy


if __name__ == "__main__":
    configs = [
        (2, 0.1, 0.2),
        (2, 0.01, 0.2),
        (2, 0.001, 0.2),
    ]

    start = time.perf_counter()

    with ProcessPoolExecutor(max_workers=2) as pool:
        results = list(pool.map(run_trial, configs))

    print(f"Completed {len(results)} trials")
    print(f"Elapsed time: {time.perf_counter() - start:.2f} seconds")
    best_config, best_accuracy = max(results, key=lambda result: result[1])

    print(f"Best configuration: {best_config}")
    print(f"Best accuracy: {best_accuracy:.4f}")