# Musique originale « éducative » pour la pub HELP-ME : calme, positive, légère.
# 100 BPM, do majeur, piano doux, glockenspiel, cordes pincées, petit rythme discret. 52,8 s = 22 mesures (version « manuel » avec les nouveautés 2026).
import numpy as np, wave
SR = 44100; BPM = 100; BEAT = 60 / BPM; BAR = 4 * BEAT; T = 22 * BAR; N = int(SR * T)
rng = np.random.default_rng(21)
out = np.zeros((N, 2)); rev = np.zeros((N, 2))

def add(sig, t0, gain=1.0, pan=0.0, send=0.0):
    i = int(round(t0 * SR)); j = min(N, i + len(sig))
    if j <= i or i < 0: return
    s = sig[:j - i] * gain
    for bus, g in ((out, 1.0), (rev, send)):
        if g: bus[i:j, 0] += s * g * (1 - max(0, pan)); bus[i:j, 1] += s * g * (1 + min(0, pan))
def lp(x, c):
    a = np.exp(-2 * np.pi * c / SR); n = len(x); y = np.empty(n); prev = 0.0; B = 4096
    for s in range(0, n, B):
        seg = x[s:s + B]; k = np.arange(len(seg))
        y[s:s + B] = (1 - a) * np.convolve(seg, a ** k)[:len(seg)] + prev * a ** (k + 1); prev = y[s + len(seg) - 1]
    return y
hp = lambda x, c: x - lp(x, c)
tt = lambda n: np.arange(n) / SR
note = lambda m: 440 * 2 ** ((m - 69) / 12)
bt = lambda bar, beat: bar * BAR + beat * BEAT

def piano(ms, d, vel=1.0):
    n = int(d * SR); t = tt(n); s = np.zeros(n)
    for m in ms:
        f = note(m)
        for h, g, dec in ((1, 1, 1.4), (2, .35, 2.5), (3, .12, 4), (4, .05, 6)):
            s += g * np.sin(2 * np.pi * f * h * t * (1 + .0004 * h * h)) * np.exp(-t * dec)
    s /= len(ms)
    s += hp(rng.normal(0, 1, n), 2000) * np.exp(-t * 120) * .03          # attaque du marteau (feutre)
    return lp(s, 4000) * np.minimum(1, t / .004) * np.minimum(1, (n - np.arange(n)) / (SR * .15)) * vel
def glock(m, d=1.4):
    n = int(d * SR); t = tt(n); f = note(m)
    return (np.sin(2 * np.pi * f * t) * np.exp(-t * 3) + .3 * np.sin(2 * np.pi * f * 2.76 * t) * np.exp(-t * 9)
            + .12 * np.sin(2 * np.pi * f * 5.4 * t) * np.exp(-t * 20)) * np.minimum(1, t / .001) * .5
def pluck(m, d=.5):
    f = note(m); p = int(SR / f); n = int(d * SR)
    y = np.zeros(n + p); y[:p] = lp(rng.uniform(-1, 1, p), 3000)
    for s in range(p, n + p, p):
        e = min(s + p, n + p); prev = y[s - p:e - p]; prev2 = np.r_[y[s - p - 1] if s - p - 1 >= 0 else 0, prev[:-1]]
        y[s:e] = .985 * .5 * (prev + prev2[:len(prev)])
    y = y[p:]; return y / (np.max(np.abs(y)) + 1e-9) * np.minimum(1, (n - np.arange(n)) / (SR * .03))
def bass(m, d):
    n = int(d * SR); t = tt(n); f = note(m)
    return (np.sin(2 * np.pi * f * t) + .2 * np.sin(4 * np.pi * f * t)) * np.minimum(1, t / .01) * np.exp(-t * 1.2) * np.minimum(1, (n - np.arange(n)) / (SR * .05))
def kick():
    n = int(.3 * SR); t = tt(n); f = 55 + 70 * np.exp(-t * 35)
    return np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * 11)
def snap():
    n = int(.12 * SR); t = tt(n); return hp(rng.normal(0, 1, n), 2200) * (np.exp(-t * 45) + .5 * np.exp(-((t - .008) * 600) ** 2)) * .45
def shaker():
    n = int(.07 * SR); t = tt(n); return hp(rng.normal(0, 1, n), 7000) * np.minimum(1, t / .012) * np.exp(-t * 55) * .14
def chime():
    n = int(1.6 * SR); t = tt(n)
    return sum(np.sin(2 * np.pi * note(m) * t) * np.exp(-t * 2.5) for m in (84, 88, 91)) / 3 * np.minimum(1, t / .002)
def swell(d=1.0):
    n = int(d * SR); t = tt(n); return lp(rng.normal(0, 1, n), 1500) * np.sin(np.pi * t / d) ** 2 * .25

# do – sol/si – la m – fa  (I – V – vi – IV), une mesure chacun
CH = [[60, 64, 67], [59, 62, 67], [57, 60, 64], [57, 60, 65]]
ROOT = [48, 47, 45, 41]
def sect(bar):
    if bar < 2: return 'intro'
    if bar < 16: return 'main'
    if bar < 17: return 'scan'
    if bar < 20: return 'main2'
    return 'outro'

for bar in range(22):
    c = CH[bar % 4]; r = ROOT[bar % 4]; s = sect(bar)
    # piano : accord sur 1, rappels doux sur 2.5 et 4
    add(piano([r + 12] + c, BAR * .9, 1), bt(bar, 0), .42, -.2, .35)
    if s != 'scan': add(piano(c, BEAT * 1.4, .6), bt(bar, 2.5), .35, -.2, .35)
    if s in ('main', 'main2'):
        arp = [c[0] + 12, c[1] + 12, c[2] + 12, c[1] + 12]
        for i in range(8): add(pluck(arp[i % 4], .45), bt(bar, i / 2), .24 if i % 2 == 0 else .16, .4, .2)
        add(bass(r, BEAT * 1.8), bt(bar, 0), .24); add(bass(r, BEAT * 1.6), bt(bar, 2), .2)
        for b in (0, 2): add(kick(), bt(bar, b), .35)
        if bar >= 3:
            for b in (1, 3): add(snap(), bt(bar, b), .45, .15, .25)
        for i in range(8): add(shaker(), bt(bar, i / 2 + .5 if i % 2 == 0 else i / 2), 1, .3)

# mélodie de glockenspiel (originale, simple et chantante)
M1 = [(0, 76), (1, 74), (1.5, 72), (2, 74), (3, 79)]
M2 = [(0, 74), (1, 72), (1.5, 71), (2, 72), (3, 67)]
M3 = [(0, 72), (1, 74), (2, 76), (2.5, 79), (3, 81)]
M4 = [(0, 77), (1, 76), (2, 72), (3, 74)]
for start in (4, 8, 12, 16):
    for k, mm in enumerate((M1, M2, M3, M4)):
        bar = start + k
        if bar == 16 or bar > 19: continue
        for b, m in mm: add(glock(m), bt(bar, b), .55, .25, .5)
# intro et fin : motif simple
for b, m in [(0, 72), (1, 76), (2, 79), (3, 84)]: add(glock(m), bt(0, b) + .1, .25, -.2, .6)
for b, m in [(0, 79), (1, 76), (2, 72), (3, 74)]: add(glock(m), bt(1, b) + .1, .22, .2, .6)
add(glock(84, 3), bt(20, 0), .3, 0, .7); add(piano([48, 60, 64, 67, 72], BAR * 1.6), bt(20, 0), .55, 0, .5)
for b, m in [(0, 79), (1, 76), (2, 72), (3, 74)]: add(glock(m), bt(21, b) + .1, .18, .2, .6)

# effets discrets, calés sur les scènes de la vidéo (temps × 1,2)
for t0 in (4.8, 9.6, 16.8, 24.0, 28.8, 33.6, 38.4, 43.2, 48.0): add(swell(.8), t0 - .6, .5)
add(chime(), 40.2, .35, 0, .5)
add(chime(), 26.0, .25, .2, .5)      # badge « NOUVEAU »
for i in range(5): add(glock(84 + (0, 2, 4, 7, 9)[i]), 29.0 + i * .85, .12, .3, .5)   # pages      # le code est reconnu

# mixage : réverbération légère, volume doux
L = int(1.8 * SR); tr = np.arange(L) / SR
for ch in range(2):
    ir = lp(rng.normal(0, 1, L), 5000) * np.exp(-tr * 3.2); ir[:int(.02 * SR)] = 0; ir /= np.sqrt(np.sum(ir ** 2))
    M = 1 << int(np.ceil(np.log2(N + L)))
    out[:, ch] += np.fft.irfft(np.fft.rfft(rev[:, ch], M) * np.fft.rfft(ir, M), M)[:N] * .45
fade = np.ones(N); k = int(1.5 * SR); fade[-k:] = np.linspace(1, 0, k) ** 1.5; fi = int(.05 * SR); fade[:fi] = np.linspace(0, 1, fi)
out *= fade[:, None]
for ch in range(2): out[:, ch] += hp(out[:, ch], 2500) * .4
out = np.tanh(out * 1.1) / np.tanh(1.1); out /= np.max(np.abs(out)) * 1.12
with wave.open('music_manuel.wav', 'wb') as w:
    w.setnchannels(2); w.setsampwidth(2); w.setframerate(SR); w.writeframes((out * 32767).astype('<i2').tobytes())
print('ok')
