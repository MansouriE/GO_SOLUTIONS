const N = 100_000_000; // nombre de  répétitions

console.time("Temps JS");

let s = 0;
for (let i = 0; i < N; i++) {
  s += 2 + 2;
}

console.timeEnd("Temps JS");
