"""Random Bluetooth packets, whole and damaged, for the comparison of blemidi.go and Engine.swift."""
import random, sys
r = random.Random(int(sys.argv[1]))
i = r.randint
for _ in range(int(sys.argv[2])):
    if r.random() < 0.15:
        print("T 0.002")
        continue
    p = [0x80 | i(0, 63)]
    status = 0
    for _ in range(i(1, 4)):
        new = r.choice([0xB0, 0xB0, 0xB0, 0x90, 0x90, 0x80, 0xD0, 0xE0, 0xF0, 0xF7, 0xF8, 0xF2])
        if new != status or r.random() < 0.5:
            p += [0x80 | i(0, 127), new]
        elif r.random() < 0.5:
            p += [0x80 | i(0, 127)]
        status = new
        kind = new & 0xF0
        p += {0xB0: [r.choice([2, 2, 2, 7]), i(0, 127)], 0x90: [i(60, 66), i(0, 127)], 0x80: [i(60, 66), 0], 0xD0: [i(0, 127)],
              0xE0: [i(0, 127), i(0, 127)]}.get(kind, [i(0, 127) for _ in range(i(0, 4))] if new == 0xF0 else [1, 2] if new == 0xF2 else [])
    if r.random() < 0.1: p = p[:i(1, len(p))]
    if r.random() < 0.05: p[i(0, len(p) - 1)] ^= 0x80
    print("K", " ".join("%x" % b for b in p))
