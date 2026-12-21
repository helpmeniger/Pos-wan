import numpy as np, wave
SR = 44100; T = 32.0; N = int(SR * T)
rng = np.random.default_rng(7)
out = np.zeros((N, 2))
BEAT = 0.5

def add(sig, t0, gain=1.0, pan=0.0):
    i = int(t0 * SR); j = min(N, i + len(sig))
    if j <= i: return
    s = sig[:j - i] * gain
    out[i:j, 0] += s * (1 - max(0, pan)); out[i:j, 1] += s * (1 + min(0, pan))

def env(n, a, d):
    t = np.arange(n) / SR
    return np.minimum(1, t / max(a, 1e-4)) * np.exp(-t / d)

def lp(x, cutoff):
    a = np.exp(-2 * np.pi * cutoff / SR); y = np.zeros_like(x); acc = 0.0
    for i in range(len(x)):
        acc = (1 - a) * x[i] + a * acc; y[i] = acc
    return y

def lp_fast(x, cutoff):  # filtre 1 pôle vectorisé (approx. par blocs) via scipy-free IIR
    from numpy.lib.stride_tricks import sliding_window_view
    a = np.exp(-2 * np.pi * cutoff / SR)
    # IIR exact via cumulative trick
    n = len(x); y = np.empty(n); prev = 0.0
    B = 4096
    for s in range(0, n, B):
        seg = x[s:s+B]; k = np.arange(len(seg))
        pw = a ** k
        y[s:s+B] = (1 - a) * np.convolve(seg, a ** np.arange(len(seg)))[:len(seg)] + prev * a ** (k + 1)
        prev = y[s + len(seg) - 1]
    return y

def kick():
    n = int(.45 * SR); t = np.arange(n) / SR
    f = 45 + 110 * np.exp(-t * 28)
    ph = 2 * np.pi * np.cumsum(f) / SR
    return np.sin(ph) * np.exp(-t * 7) * 1.0 + rng.normal(0, 1, n) * np.exp(-t * 300) * .15

def clap():
    n = int(.25 * SR); t = np.arange(n) / SR
    nz = rng.normal(0, 1, n)
    nz = nz - lp_fast(nz, 900)
    e = np.exp(-t * 22) + .6 * np.exp(-((t - .012) * 400) ** 2) + .5 * np.exp(-((t - .024) * 400) ** 2)
    return nz * e * .5

def hat(open_=False):
    n = int((.18 if open_ else .05) * SR); t = np.arange(n) / SR
    nz = rng.normal(0, 1, n); nz = nz - lp_fast(nz, 7000)
    return nz * np.exp(-t * (18 if open_ else 70)) * .35

def saw(f, n, det=0.0):
    t = np.arange(n) / SR
    return 2 * ((t * f * (1 + det)) % 1) - 1

def note(m): return 440 * 2 ** ((m - 69) / 12)

# accords (Am F C G), 1 accord par mesure de 2 s
CH = [[57, 60, 64], [53, 57, 60], [48, 52, 55], [55, 59, 62]]
ROOT = [45, 41, 48, 43]

# --- pad (toute la durée)
for bar in range(16):
    t0 = bar * 2; c = CH[bar % 4]; n = int(2.05 * SR)
    sig = sum(saw(note(m), n, d) for m in c for d in (-.004, .004)) / 6
    cut = 900 if bar < 2 else (1600 if bar < 6 else 2200)
    sig = lp_fast(sig, cut) * np.minimum(1, np.arange(n) / (SR * .25)) * np.minimum(1, (n - np.arange(n)) / (SR * .1))
    g = .10 if bar < 2 else .07
    add(sig, t0, g, -.3); add(sig, t0 + .012, g, .3)

def drums_on(t):  # pas de batterie : intro et montée du scan
    return 4 <= t < 12 or 14.4 <= t < 31

# --- batterie, basse
for b in range(int(T / BEAT)):
    t = b * BEAT
    if drums_on(t):
        add(kick(), t, .9)
        if b % 2 == 1 and t >= 8: add(clap(), t, .55, .1)
    if 4 <= t < 31:
        add(hat(), t + .25, .5, .25)
        if t >= 8 and b % 2 == 1: add(hat(True), t + .25, .25, -.25)
        if 12 <= t < 14.4: add(hat(), t, .45, -.2)  # tension pendant le scan
    # basse en croches, compressée par la grosse caisse
    if 4 <= t < 31 and not (12 <= t < 14.4):
        m = ROOT[(int(t // 2)) % 4]
        for k in (0, .25):
            n = int(.24 * SR)
            s = lp_fast(saw(note(m), n) + .6 * np.sin(2 * np.pi * note(m - 12) * np.arange(n) / SR), 500)
            e = env(n, .005, .12) * (0.45 if k == 0 else 1.0)
            add(s * e, t + k, .32)

# --- arpège (pluck) des écrans de l'application et de la fin
for i in range(int((31 - 14.4) / .125)):
    t = 14.4 + i * .125
    c = CH[(int(t // 2)) % 4]
    m = (c + [x + 12 for x in c])[i % 6] + 12
    n = int(.22 * SR)
    s = (saw(note(m), n) * .5 + np.sin(2 * np.pi * note(m) * np.arange(n) / SR)) * env(n, .002, .07)
    add(lp_fast(s, 3500), t, .09, .4 if i % 2 else -.4)

# --- effets
def riser(dur):
    n = int(dur * SR); t = np.arange(n) / SR
    nz = rng.normal(0, 1, n); x = t / dur
    hp = nz - lp_fast(nz, 600)
    return hp * x ** 2.2 * .5
def impact():
    n = int(1.6 * SR); t = np.arange(n) / SR
    boom = np.sin(2 * np.pi * (38 + 60 * np.exp(-t * 9)) * t) * np.exp(-t * 2.2)
    nz = rng.normal(0, 1, n) * np.exp(-t * 6) * .4
    return boom + lp_fast(nz, 2500)
def whoosh(dur=.6):
    n = int(dur * SR); t = np.arange(n) / SR
    nz = rng.normal(0, 1, n); x = t / dur
    return lp_fast(nz, 1800) * np.sin(np.pi * x) ** 2 * .9
def beep():
    n = int(.13 * SR); t = np.arange(n) / SR
    return np.sin(2 * np.pi * 1850 * t) * np.minimum(1, t / .003) * np.minimum(1, (n - np.arange(n)) / (SR * .01)) * .5
def shimmer():
    n = int(2.2 * SR); t = np.arange(n) / SR
    s = sum(np.sin(2 * np.pi * note(m) * t) for m in (81, 84, 88, 93)) / 4
    return s * env(n, .01, .7) * .5
def pop():
    n = int(.08 * SR); t = np.arange(n) / SR
    return np.sin(2 * np.pi * (900 - 5000 * t) * t) * np.exp(-t * 60) * .5

add(riser(2.0), 2.0, .6); add(riser(1.0), 7.0, .6); add(riser(2.2), 12.2, .5); add(riser(1.0), 23.0, .6); add(riser(1.0), 27.0, .6)
for t0 in (4.0, 8.0, 14.4, 24.0, 28.0): add(impact(), t0, .7)
for t0 in (11.95, 16.95): add(whoosh(), t0 - .3, .6)
add(shimmer(), .2, .8); add(shimmer(), 28.7, .6)
add(beep(), 14.3, .7)
for i in range(12): add(pop(), 5.0 + i * .06, .5, (i % 3 - 1) * .5)
for i, t0 in enumerate([8.1, 9.1, 10.1, 18.75, 20.35, 21.95, 24.1, 24.6, 25.3, 26.0]): add(pop(), t0, .45)

# --- mixage
fade = np.ones(N); k = int(.8 * SR); fade[-k:] = np.linspace(1, 0, k) ** 1.5
out *= fade[:, None]
out = np.tanh(out * 1.4) / np.tanh(1.4)
out /= np.max(np.abs(out)) * 1.05
with wave.open('music.wav', 'wb') as w:
    w.setnchannels(2); w.setsampwidth(2); w.setframerate(SR)
    w.writeframes((out * 32767).astype('<i2').tobytes())
print('ok', out.shape)
