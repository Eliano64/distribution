import os
import random
import time


def sample_score(mu: float, sigma: float) -> float:
    while True:
        s = random.gauss(mu, sigma)
        if 0.0 <= s <= 100.0:
            return round(s, 1)


def generate_text(num: int, mu: float, sigma: float, out_path: str) -> int:
    random.seed(None)
    t0 = time.perf_counter()
    with open(out_path, "w", encoding="utf-8", newline="\n") as f:
        for sid in range(1, num + 1):
            chinese = sample_score(mu, sigma)
            math = sample_score(mu, sigma)
            english = sample_score(mu, sigma)
            composite = sample_score(mu, sigma)
            f.write(f"{sid},{chinese},{math},{english},{composite}\n")
    t1 = time.perf_counter()
    ms = int(round((t1 - t0) * 1000))
    print(ms)
    return ms


def main() -> None:
    out_path = os.path.abspath(os.path.join("2252964-hw2-q1-run","2252964-hw2.txt"))
    generate_text(512*32*8, 75.0, 12.0, out_path)


if __name__ == "__main__":
    main()