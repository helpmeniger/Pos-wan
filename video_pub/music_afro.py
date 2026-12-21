# Musique originale afro (afro-house / afrobeats, 120 BPM) pour la pub HELP-ME, calée sur les scènes.
import numpy as np, wave
SR = 44100; T = 32.0; N = int(SR * T)
rng = np.random.default_rng(11)
out = np.zeros((N, 2))
rev = np.zeros((N, 2))
S16 = 0.125; SWING = 0.022   # croches doubles légèrement « swinguées »

def add(sig, t0, gain=1.0, pan=0.0, send=0.0):
    i = int(round(t0 * SR)); j = min(N, i + len(sig))
    if j <= i or i < 0: return
    s = sig[:j - i] * gain
    for bus, g in ((out, 1.0), (rev, send)):
        if g: bus[i:j, 0] += s * g * (1 - max(0, pan)); bus[i:j, 1] += s * g * (1 + min(0, pan))

def lp(x, cutoff):
    a = np.exp(-2 * np.pi * cutoff / SR); n = len(x); y = np.empty(n); prev = 0.0; B = 4096
    for s in range(0, n, B):
        seg = x[s:s + B]; k = np.arange(len(seg))
        y[s:s + B] = (1 - a) * np.convolve(seg, a ** k)[:len(seg)] + prev * a ** (k + 1)
        prev = y[s + len(seg) - 1]
    return y
hp = lambda x, c: x - lp(x, c)
def tt(n): return np.arange(n) / SR
def note(m): return 440 * 2 ** ((m - 69) / 12)
def pos(bar, i): return bar * 2 + i * S16 + (SWING if i % 2 else 0)

# ---------- instruments ----------
def kick():
    n = int(.4 * SR); t = tt(n); f = 48 + 120 * np.exp(-t * 32)
    return np.tanh(1.6 * np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * 8)) + rng.normal(0, 1, n) * np.exp(-t * 400) * .2
def rim():
    n = int(.09 * SR); t = tt(n)
    return (np.sin(2 * np.pi * 1700 * t) * .6 + hp(rng.normal(0, 1, n), 2500) * .5) * np.exp(-t * 70)
def clap():
    n = int(.22 * SR); t = tt(n); nz = hp(rng.normal(0, 1, n), 1100)
    e = np.exp(-t * 24) + .7 * np.exp(-((t - .011) * 450) ** 2) + .6 * np.exp(-((t - .022) * 450) ** 2)
    return nz * e * .5
def shaker(acc):
    n = int(.07 * SR); t = tt(n); nz = hp(rng.normal(0, 1, n), 6000)
    return nz * np.minimum(1, t / .012) * np.exp(-t * 55) * (.38 if acc else .2)
def conga(f, slap=False):
    n = int(.3 * SR); t = tt(n); ff = f * (1 + .25 * np.exp(-t * 40))
    s = np.sin(2 * np.pi * np.cumsum(ff) / SR) * np.exp(-t * (14 if not slap else 22))
    if slap: s += hp(rng.normal(0, 1, n), 1500) * np.exp(-t * 90) * .5
    return s * .55
def talking(f0, up=True):
    n = int(.35 * SR); t = tt(n); bend = 1 + (.35 if up else -.25) * np.minimum(1, t / .12)
    return np.sin(2 * np.pi * np.cumsum(f0 * bend) / SR) * np.exp(-t * 9) * .5
def logdrum(m, dur=.42):
    n = int(dur * SR); t = tt(n); f = note(m) * (1 + .18 * np.exp(-t * 18))
    ph = 2 * np.pi * np.cumsum(f) / SR
    s = np.sin(ph) + .35 * np.sin(2 * ph) + .12 * np.sin(3 * ph)
    return np.tanh(2.2 * s * np.exp(-t * 5.5)) * np.minimum(1, t / .004)
def marimba(m, d=.45):
    n = int(d * SR); t = tt(n); f = note(m)
    return (np.sin(2 * np.pi * f * t) * np.exp(-t * 7) + .45 * np.sin(2 * np.pi * f * 3.93 * t) * np.exp(-t * 30)) * np.minimum(1, t / .002) * .5
def kalimba(m, d=.8):
    n = int(d * SR); t = tt(n); f = note(m)
    return (np.sin(2 * np.pi * f * t) + .3 * np.sin(2 * np.pi * f * 5.4 * t) * np.exp(-t * 25)) * np.exp(-t * 4.5) * np.minimum(1, t / .001) * .45
def keys(ms, d):
    n = int(d * SR); t = tt(n)
    s = sum(np.sin(2 * np.pi * note(m) * t) + .2 * np.sin(2 * np.pi * note(m) * 2 * t) * np.exp(-t * 6) for m in ms) / len(ms)
    trem = 1 + .12 * np.sin(2 * np.pi * 5 * t)
    return s * trem * np.minimum(1, t / .01) * np.exp(-t * 1.1) * np.minimum(1, (n - np.arange(n)) / (SR * .05))
def pad(ms, d):
    n = int(d * SR); t = tt(n)
    s = sum(2 * ((t * note(m) * (1 + dd)) % 1) - 1 for m in ms for dd in (-.005, .005)) / (2 * len(ms))
    return lp(s, 1300) * np.minimum(1, t / .4) * np.minimum(1, (n - np.arange(n)) / (SR * .2))

# ---------- harmonie : Dm9 – G – Cmaj7 – Am7 (couleur afro, la mineur / do majeur) ----------
CH = [[62, 65, 69, 72], [59, 62, 67, 71], [60, 64, 67, 71], [57, 60, 64, 67]]
ROOT = [38, 43, 36, 45]
PENTA = [57, 60, 62, 64, 67, 69, 72, 74, 76, 79]

def bar_of(t): return int(t // 2)
def sect(t):
    if t < 4: return 'intro'
    if t < 8: return 'drop'
    if t < 12: return 'full'
    if t < 14.4: return 'break'
    if t < 28: return 'full2'
    return 'end'

for bar in range(16):
    c = CH[bar % 4]; r = ROOT[bar % 4]; t0 = bar * 2
    s = sect(t0)
    # nappes et piano électrique
    add(pad(c, 2.1), t0, .13 if s == 'intro' else .08, -.25)
    if s not in ('intro',):
        for k in (0, 0.75, 1.5):           # accords syncopés
            add(keys(c, .55), t0 + k + (SWING if k % .25 else 0), .26, .25)
    for i in range(16):
        t = pos(bar, i)
        if t >= 31.2: continue
        sc = sect(t)
        # shaker
        if sc != 'intro' or t >= 2:
            add(shaker(i % 4 == 2), t, 2.0 if sc != 'intro' else 1.2, .35)
        drums = sc in ('drop', 'full', 'full2', 'end')
        if drums:
            if i in (0, 6, 8, 14) or (sc != 'drop' and i == 11): add(kick(), t, .62)   # tresillo afro
            if i in (4, 12): add(clap(), t, .75, -.1)
            if i in (3, 7, 10, 15) and sc != 'drop': add(rim(), t, .55, .3)
            # log drum (amapiano)
            if i in (0, 3, 6, 10, 13):
                m = r + (12 if i in (6, 13) else 0) + (7 if i == 10 else 0)
                add(logdrum(m, .38), t, .3)
        if sc in ('full', 'break', 'full2', 'end'):
            # congas : motif ouvert / slap
            pat = {2: (330, False), 5: (247, False), 9: (330, True), 11: (220, False), 14: (247, False), 15: (330, True)}
            if i in pat: add(conga(*pat[i]), t, .55, -.35)
        if sc in ('full2', 'end') and bar % 2 == 1 and i in (12, 13, 14, 15):
            add(talking(180 if i % 2 else 140, i != 15), t, .5, .2)

# ---------- mélodies ----------
motif = [69, 72, 74, 76, 74, 72, 69, 67]
for k, m in enumerate(motif):                      # kalimba de l'intro (logo)
    add(kalimba(m + 12, 1.0), .2 + k * .25 + (SWING if k % 2 else 0), .55, (k % 2 - .5) * .6, .7)
add(kalimba(81, 1.6), 2.4, .5); add(kalimba(76, 1.6), 2.9, .45, .3); add(kalimba(84, 1.8), 3.4, .5, -.3)
rng2 = np.random.default_rng(3)
mel = [0, 2, 3, 4, 3, 2, 4, 5, 7, 5, 4, 3, 2, 3, 0, 2]
for bar in range(7, 16):                            # marimba : réponse en croches
    t0 = bar * 2
    if 12 <= t0 < 14 or t0 >= 31: continue
    for i in range(0, 16, 2):
        if (i // 2 + bar) % 3 == 2: continue
        m = PENTA[mel[(i // 2 + bar * 3) % 16]] + 12
        add(marimba(m), pos(bar, i), .75, .45 if i % 4 else -.2, .3)
for k, m in enumerate([76, 74, 72, 69, 72, 74]):   # pendant le scan
    add(kalimba(m + 12, .9), 12.1 + k * .375, .4, (k % 2 - .5) * .7, .8)

# ---------- effets synchronisés ----------
def riser(d):
    n = int(d * SR); t = tt(n); return hp(rng.normal(0, 1, n), 700) * (t / d) ** 2.3 * .5
def impact():
    n = int(1.6 * SR); t = tt(n)
    return np.sin(2 * np.pi * (36 + 60 * np.exp(-t * 9)) * t) * np.exp(-t * 2.2) + lp(rng.normal(0, 1, n) * np.exp(-t * 6), 2500) * .4
def whoosh(d=.6):
    n = int(d * SR); t = tt(n); return lp(rng.normal(0, 1, n), 1800) * np.sin(np.pi * t / d) ** 2 * .9
def beep():
    n = int(.13 * SR); t = tt(n)
    return np.sin(2 * np.pi * 1850 * t) * np.minimum(1, t / .003) * np.minimum(1, (n - np.arange(n)) / (SR * .01)) * .5
def pop():
    n = int(.08 * SR); t = tt(n); return np.sin(2 * np.pi * (900 - 5000 * t) * t) * np.exp(-t * 60) * .5

add(riser(2.0), 2.0, .5); add(riser(1.0), 7.0, .5); add(riser(2.2), 12.2, .45); add(riser(1.0), 23.0, .5); add(riser(1.0), 27.0, .5)
for t0 in (4.0, 8.0, 14.4, 24.0, 28.0): add(impact(), t0, .7, 0, .5)
for t0 in (11.95, 16.95): add(whoosh(), t0 - .3, .5)
add(beep(), 14.3, .7)
for i in range(12): add(pop(), 5.0 + i * .06, .35, (i % 3 - 1) * .5)
for t0 in [8.1, 9.1, 10.1, 18.75, 20.35, 21.95, 24.1, 24.6, 25.3, 26.0]: add(pop(), t0, .35)
# accord final tenu
add(keys([57, 60, 64, 67, 72], 3.0), 30.0, .35); add(kalimba(81, 2.0), 30.0, .5)


# ---------- couche épique : tambours de guerre, braams, chœurs ----------
def taiko(big=True):
    n = int(1.2 * SR); t = tt(n); f = (62 if big else 95) * (1 + .5 * np.exp(-t * 30))
    body = np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * (4 if big else 7))
    skin = lp(rng.normal(0, 1, n), 1200) * np.exp(-t * 25) * .6
    return np.tanh(1.8 * (body + skin))
def braam(root, d=2.6):
    n = int(d * SR); t = tt(n)
    s = sum(2 * ((t * note(m) * (1 + dd)) % 1) - 1 for m in (root, root + 7, root + 12, root + 15) for dd in (-.006, 0, .006))
    s = s / 12
    # filtre qui s'ouvre puis se referme
    out_ = np.zeros(n); B = int(.05 * SR)
    for k in range(0, n, B):
        c = 250 + 2600 * np.sin(np.pi * min(1, k / n * 1.6)) ** 2
        out_[k:k + B] = lp(s[k:k + B + 0], c)[:len(out_[k:k + B])]
    return np.tanh(2 * out_) * np.minimum(1, t / .03) * np.exp(-t * .7)
def choir(ms, d):
    n = int(d * SR); t = tt(n); s = np.zeros(n)
    for m in ms:
        f0 = note(m); vib = 1 + .006 * np.sin(2 * np.pi * 5.2 * t + m)
        ph = 2 * np.pi * np.cumsum(f0 * vib) / SR
        for h in range(1, 14):
            fh = f0 * h
            w = np.exp(-((fh - 750) / 260) ** 2) + .7 * np.exp(-((fh - 1150) / 300) ** 2) + .25 * np.exp(-((fh - 2600) / 400) ** 2) + .15 / h
            s += w * np.sin(h * ph)
    s /= len(ms) * 3
    return s * np.minimum(1, t / .35) * np.minimum(1, (n - np.arange(n)) / (SR * .3))

# intro : tambours qui accélèrent jusqu'au drop
for t0, big in [(0.0, True), (1.0, True), (1.5, False), (2.0, True), (2.5, False), (3.0, True), (3.25, False), (3.5, True), (3.625, False), (3.75, True), (3.875, False)]:
    add(taiko(big), t0, .5 if big else .38, 0, .5)
for t0 in (8.0, 14.4, 24.0):
    add(taiko(True), t0, .5, -.2, .5); add(taiko(True), t0 + .25, .35, .2, .5)
# braams de cinéma
add(braam(33), 4.0, .38, 0, .4); add(braam(33, 3.2), 28.0, .42, 0, .5); add(braam(36, 2.0), 14.4, .28, 0, .4)
# chœurs sur les accords
for bar in list(range(4, 6)) + list(range(7, 14)) + list(range(14, 16)):
    t0 = bar * 2
    if t0 >= 31.5: continue
    c = [m - 12 for m in CH[bar % 4][:3]] + [CH[bar % 4][0]]
    add(choir(c, 2.1), t0, .34 if bar < 14 else .42, (bar % 2 - .5) * .3, .6)
# chœur final tenu
add(choir([45, 52, 57, 64], 3.6), 28.3, .3, 0, .7)

# ---------- mixage ----------
# réverbération (réponse impulsionnelle de bruit décroissant, 2,4 s, stéréo)
L = int(2.4 * SR); tr = np.arange(L) / SR
for ch in range(2):
    ir = lp(rng.normal(0, 1, L), 5000) * np.exp(-tr * 2.6); ir[:int(.02 * SR)] = 0; ir /= np.sqrt(np.sum(ir ** 2))
    M = 1 << int(np.ceil(np.log2(N + L)))
    wet = np.fft.irfft(np.fft.rfft(rev[:, ch], M) * np.fft.rfft(ir, M), M)[:N]
    out[:, ch] += wet * .55
fade = np.ones(N); k = int(.9 * SR); fade[-k:] = np.linspace(1, 0, k) ** 1.5
out *= fade[:, None]
for ch in range(2):
    out[:, ch] += hp(out[:, ch], 2500) * .6 - lp(out[:, ch], 70) * .35   # présence (haut-parleurs de téléphone)
out = np.tanh(out * 1.3) / np.tanh(1.3)
out /= np.max(np.abs(out)) * 1.05
with wave.open('music_afro.wav', 'wb') as w:
    w.setnchannels(2); w.setsampwidth(2); w.setframerate(SR)
    w.writeframes((out * 32767).astype('<i2').tobytes())
print('ok')
