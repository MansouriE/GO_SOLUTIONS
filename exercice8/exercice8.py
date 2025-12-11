import time

N = 100_000_000  # nombre de répétitions

start = time.time()

s = 0
for _ in range(N):
    s += 2 + 2

elapsed = (time.time() - start) * 1000  # convertir en millisecondes

print(f"Temps Python : {elapsed:.2f}ms")