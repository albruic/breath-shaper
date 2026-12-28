"""Random settings and MIDI messages for the comparison of engine.go and Engine.java."""
import json, random, sys
r = random.Random(int(sys.argv[1]))
i = lambda a, b: r.randint(a, b)
for _ in range(int(sys.argv[2])):
    k = r.random()
    if k < 0.06:
        s = {}
        for key, make in {
            "breath_cc_in": lambda: r.choice([2, 2, 2, 1, 11, 130]), "breath_cc_out": lambda: r.choice([2, 2, 7, 11, 74]),
            "in_min": lambda: i(-5, 90), "in_max": lambda: i(0, 135), "out_min": lambda: i(0, 127), "out_max": lambda: i(0, 127),
            "curve": lambda: round(r.uniform(0.0, 4.5), 2), "vel_curve": lambda: round(r.uniform(0.0, 4.5), 2),
            "smoothing_ms": lambda: r.choice([0, 0, 0, 5, 20, 200]),
            "copy_cc11": lambda: r.random() < .5, "copy_cc7": lambda: r.random() < .3, "copy_aftertouch": lambda: r.random() < .3,
            "vel_mode": lambda: r.choice(["curve", "fixed", "breath", "breath", "odd"]),
            "vel_fixed": lambda: i(0, 130), "vel_min": lambda: i(0, 127), "vel_max": lambda: i(0, 127),
            "attack_ms": lambda: r.choice([0, 0, 5, 12, 30, 300]),
            "transpose": lambda: r.choice([0, 0, -2, 3, 7, -30]), "octave": lambda: r.choice([0, 0, -1, 1, 4, -4, -9]),
            "out_channel": lambda: r.choice([0, 0, 0, 1, 2, 16, 40]), "block_program": lambda: r.random() < .5,
            "block_bend": lambda: r.random() < .3, "block_aftertouch": lambda: r.random() < .3,
            "block_notes": lambda: r.random() < .3, "keep_from": lambda: r.choice([-1, -9, 61, 64, 65, 200]), "keep_to": lambda: r.choice([-1, 60, 63, 66, 127]),
            "block_cc": lambda: r.choice(["", "", "1", "64, 1", " 7 ; 60-70,3", "70 \u2013 66 0", "100-200", "1 2 3 5,6 119 120 123", "abc 1234"])}.items():
            if r.random() < 0.35: s[key] = make()
        print("S", json.dumps(s))
    elif k < 0.50: print("M %x 2 %x" % (0xB0 | r.choice([0, 0, 0, 3]), i(0, 127)))
    elif k < 0.72: print("M %x %x %x" % (0x90 | i(0, 1), i(60, 66), r.choice([0, i(1, 127), i(1, 127)])))
    elif k < 0.80: print("M %x %x %x" % (0x80 | i(0, 1), i(60, 66), i(0, 127)))
    elif k < 0.82: print("M %x %x %x" % (r.choice([0xB0, 0xE0, 0xA0, 0xB5]), i(0, 127), i(0, 127)))
    elif k < 0.84: print("M", r.choice(["b0 1 %x" % i(0, 127), "b0 40 7f", "b0 40 0", "b3 40 7f", "e0 0 40", "b0 0 1", "b0 20 1", "b0 7b 0", "a0 3e 9"]))
    elif k < 0.86: print("M %x %x" % (r.choice([0xC0, 0xD0]), i(0, 127)))
    elif k < 0.87: print("M", r.choice(["f8", "fe", "f2 10 20", "f3 5"]))
    else: print("T", r.choice([0.002, 0.0021, 0.01]))
