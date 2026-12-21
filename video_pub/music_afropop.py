# Musique originale afro-pop (100 BPM, ré bémol majeur) pour la pub HELP-ME : guitare highlife,
# voix « ooh » synthétique, piano électrique, percussions légères. Durée 38,4 s = 16 mesures.
import numpy as np, wave
SR = 44100; BPM = 100; BEAT = 60 / BPM; BAR = 4 * BEAT; T = 16 * BAR; N = int(SR * T)
rng = np.random.default_rng(5)
out = np.zeros((N, 2)); rev = np.zeros((N, 2))
SW = 0.03   # swing des doubles croches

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
def b2t(bar, beat): return bar * BAR + beat * BEAT + (SW if abs(beat * 4 - round(beat * 4)) < 1e-6 and round(beat * 4) % 2 == 1 else 0)

# ---------- instruments ----------
def guitar(m, d=1.2, bright=.5):
    """Corde pincée (Karplus-Strong vectorisé par période)."""
    f = note(m); p = int(SR / f); n = int(d * SR)
    y = np.zeros(n + p); y[:p] = lp(rng.uniform(-1, 1, p), 2500 + 4000 * bright)
    dec = .996
    for s in range(p, n + p, p):
        e = min(s + p, n + p); prev = y[s - p:e - p]; prev2 = y[s - p - 1:e - p - 1] if s - p - 1 >= 0 else np.r_[0, prev[:-1]]
        y[s:e] = dec * .5 * (prev + prev2[:len(prev)])
    y = y[p:]; return y / (np.max(np.abs(y)) + 1e-9) * np.minimum(1, tt(n) / .002)
def ep(ms, d):  # piano électrique
    n = int(d * SR); t = tt(n)
    s = sum(np.sin(2 * np.pi * note(m) * t) + .25 * np.sin(2 * np.pi * note(m) * 2 * t) * np.exp(-t * 5) + .1 * np.sin(2 * np.pi * note(m) * 7 * t) * np.exp(-t * 30) for m in ms) / len(ms)
    return s * (1 + .1 * np.sin(2 * np.pi * 4.5 * t)) * np.exp(-t * .9) * np.minimum(1, t / .006) * np.minimum(1, (n - np.arange(n)) / (SR * .08))
def pad(ms, d):
    n = int(d * SR); t = tt(n)
    s = sum(2 * ((t * note(m) * (1 + dd)) % 1) - 1 for m in ms for dd in (-.004, .004)) / (2 * len(ms))
    return lp(s, 1100) * np.minimum(1, t / .6) * np.minimum(1, (n - np.arange(n)) / (SR * .4))
def bass(m, d):
    n = int(d * SR); t = tt(n); f = note(m)
    return np.tanh(1.5 * (np.sin(2 * np.pi * f * t) + .3 * np.sin(4 * np.pi * f * t))) * np.minimum(1, t / .01) * np.exp(-t * .8) * np.minimum(1, (n - np.arange(n)) / (SR * .05))
def kick():
    n = int(.35 * SR); t = tt(n); f = 50 + 90 * np.exp(-t * 30)
    return np.sin(2 * np.pi * np.cumsum(f) / SR) * np.exp(-t * 9)
def rim():
    n = int(.08 * SR); t = tt(n); return (np.sin(2 * np.pi * 1600 * t) * .6 + hp(rng.normal(0, 1, n), 2500) * .4) * np.exp(-t * 75)
def snap():
    n = int(.15 * SR); t = tt(n); nz = hp(rng.normal(0, 1, n), 1800)
    return nz * (np.exp(-t * 35) + .5 * np.exp(-((t - .01) * 500) ** 2)) * .5
def shaker(acc):
    n = int(.08 * SR); t = tt(n); return hp(rng.normal(0, 1, n), 6500) * np.minimum(1, t / .015) * np.exp(-t * 50) * (.32 if acc else .16)
def conga(f, slap=False):
    n = int(.3 * SR); t = tt(n); ff = f * (1 + .2 * np.exp(-t * 40))
    s = np.sin(2 * np.pi * np.cumsum(ff) / SR) * np.exp(-t * (13 if not slap else 22))
    if slap: s += hp(rng.normal(0, 1, n), 1500) * np.exp(-t * 90) * .5
    return s * .5
def talking(f0, up=True):
    n = int(.35 * SR); t = tt(n); bend = 1 + (.35 if up else -.25) * np.minimum(1, t / .12)
    return np.sin(2 * np.pi * np.cumsum(f0 * bend) / SR) * np.exp(-t * 9) * .45
def voice(notes_, vowel_mix=.3):
    """Voix « ooh / aah » : notes (t0, durée, midi) liées par portamento, vibrato, formants."""
    t_end = max(a + d for a, d, _ in notes_) + .4; n = int(t_end * SR); t = tt(n)
    f = np.full(n, note(notes_[0][2])); amp = np.zeros(n)
    for a, d, m in notes_:
        i, j = int(a * SR), int((a + d) * SR); f[i:] = note(m)
        e = np.ones(j - i); r = int(.06 * SR); e[:r] = np.linspace(0, 1, r); rr = int(.12 * SR); e[-rr:] *= np.linspace(1, 0, rr)
        amp[i:j] = np.maximum(amp[i:j], e)
    f = lp(lp(f, 12), 12)                                     # glissés doux
    vib = 1 + .009 * np.sin(2 * np.pi * 5.3 * t) * np.minimum(1, t / .5)
    ph = 2 * np.pi * np.cumsum(f * vib) / SR; s = np.zeros(n)
    F = [(350 + 400 * vowel_mix, 120), (900 + 250 * vowel_mix, 160), (2600, 300)]
    for h in range(1, 20):
        fh = note(64) * h  # pondération approx. sur la hauteur moyenne
        w = sum(g * np.exp(-((f * h - fc) / bw) ** 2) for (fc, bw), g in zip(F, (1, .6, .25))) + .04 / h
        s += w * np.sin(h * ph)
    s += hp(rng.normal(0, 1, n), 4000) * .02 * amp                    # souffle
    return s * lp(amp, 30) * .5

# ---------- harmonie : si♭m – ré♭ – la♭ – mi♭ (boucle d'une mesure par accord) ----------
CH = [[58, 61, 65], [61, 65, 68], [60, 63, 68], [58, 63, 66]]     # Bbm, Db, Ab/C, Ebm/Bb
ROOT = [46, 49, 44, 39]
def sect(bar):
    if bar < 2: return 'intro'
    if bar < 4: return 'verse'
    if bar < 6: return 'full'
    if bar < 7: return 'break'      # scan (14,4 → 17,3 s)
    if bar < 12: return 'full2'
    if bar < 14: return 'numbers'
    return 'end'

for bar in range(16):
    c = CH[bar % 4]; r = ROOT[bar % 4]; s = sect(bar); t0 = bar * BAR
    add(pad(c, BAR + .1), t0, .07 if s in ('intro', 'break', 'end') else .04, -.3, .5)
    # guitare highlife : arpège en doubles croches
    arp = [c[0] + 12, c[1] + 12, c[2] + 12, c[1] + 12, c[0] + 24, c[2] + 12, c[1] + 12, c[2] + 12]
    for i in range(16):
        if s == 'end' and bar == 15 and i > 3: break
        if i % 2 == 1 and s in ('intro',): continue
        add(guitar(arp[i % 8], .7, .6), b2t(bar, i / 4), .2 if i % 4 == 0 else .14, .45, .3)
    if s not in ('intro', 'break'):
        for b in (0, 1.5, 2.5):                             # piano syncopé
            add(ep(c + [c[0] + 12], .7), b2t(bar, b), .18, -.35, .3)
        add(bass(r, BEAT * 2.6), t0, .28); add(bass(r, BEAT * 1.2), b2t(bar, 2.75), .24); add(bass(r + 7, BEAT * .9), b2t(bar, 3.5), .18)
    for i in range(16):
        tb = b2t(bar, i / 4)
        if s != 'intro' or bar == 1: add(shaker(i % 4 == 2), tb, 1.0 if s != 'intro' else .6, .35)
        if s in ('verse', 'full', 'full2', 'numbers', 'end'):
            if i in (0, 7, 8) or (s != 'verse' and i == 14): add(kick(), tb, .45)
            if i in (4, 12): add(rim(), tb, .45, -.2); add(snap(), tb, .35, .2, .2)
        if s in ('full', 'break', 'full2', 'numbers', 'end'):
            pat = {2: (330, False), 6: (247, False), 10: (330, True), 11: (220, False), 15: (247, True)}
            if i in pat: add(conga(*pat[i]), tb, .5, -.4)
        if s == 'numbers' and i in (12, 13, 14, 15): add(talking(170 if i % 2 else 130, i != 15), tb, .45, .2)

# ---------- mélodie originale (voix) : phrases de 2 mesures ----------
A = [(0, 1, 68), (1, .5, 70), (1.5, 1.5, 68), (3, 1, 65), (4, .5, 63), (4.5, .5, 65), (5, 2.5, 61)]
B = [(0, .5, 61), (.5, .5, 63), (1, 1, 65), (2, 1, 68), (3, 1.5, 70), (4.5, .5, 68), (5, 1, 65), (6, 1.5, 63)]
C = [(0, 1.5, 73), (1.5, .5, 70), (2, 1, 68), (3, 1, 70), (4, 1, 68), (5, .5, 65), (5.5, 2, 68)]
D = [(0, 1, 65), (1, 1, 63), (2, 1, 61), (3, 1, 63), (4, 3, 61)]
def phrase(ph, bar, gain, pan=0, shift=0, vowel=.3):
    ns = [(a * BEAT, d * BEAT, m + shift) for a, d, m in ph]
    add(voice(ns, vowel), bar * BAR + .02, gain, pan, .55)
for bar, ph in [(2, A), (4, B), (8, A), (10, C), (12, B), (14, D)]:
    phrase(ph, bar, .85)
for bar, ph in [(10, C), (14, D)]:          # harmonie à la tierce dans les refrains
    phrase([(a, d, m - 4 if m not in (61, 66) else m - 3) for a, d, m in ph], bar, .25, .3, 0, .5)
# « ooh » d'ouverture
add(voice([(0, BAR * 1.8, 68)], .1), .3, .35, -.2, .7); add(voice([(0, BAR * 1.0, 73)], .1), BAR + .3, .25, .2, .7)

# ---------- effets synchronisés (temps de la vidéo × 1,2) ----------
def riser(d):
    n = int(d * SR); t = tt(n); return hp(rng.normal(0, 1, n), 800) * (t / d) ** 2.3 * .45
def impact():
    n = int(1.6 * SR); t = tt(n)
    return np.sin(2 * np.pi * (40 + 55 * np.exp(-t * 9)) * t) * np.exp(-t * 2.5) + lp(rng.normal(0, 1, n) * np.exp(-t * 7), 2200) * .35
def whoosh(d=.7):
    n = int(d * SR); t = tt(n); return lp(rng.normal(0, 1, n), 1800) * np.sin(np.pi * t / d) ** 2 * .8
def beep():
    n = int(.13 * SR); t = tt(n)
    return np.sin(2 * np.pi * 1850 * t) * np.minimum(1, t / .003) * np.minimum(1, (n - np.arange(n)) / (SR * .01)) * .45
def pop():
    n = int(.08 * SR); t = tt(n); return np.sin(2 * np.pi * (900 - 5000 * t) * t) * np.exp(-t * 60) * .45
K = 1.2
add(riser(1.6), 4.8 - 1.6, .4); add(riser(2.6), 17.28 - 2.6, .4); add(riser(1.2), 28.8 - 1.2, .4); add(riser(1.2), 33.6 - 1.2, .4)
for t0 in (4.8, 9.6, 17.28, 28.8, 33.6): add(impact(), t0, .45, 0, .4)
for t0 in (12 * K, 17 * K): add(whoosh(), t0 - .35, .45)
add(beep(), 14.3 * K, .6)
for i in range(12): add(pop(), (5.0 + i * .06) * K, .3, (i % 3 - 1) * .5)
for t0 in [8.1, 9.1, 10.1, 18.75, 20.35, 21.95, 24.1, 24.6, 25.3, 26.0]: add(pop(), t0 * K, .3)
add(ep([49, 56, 61, 65, 68], 4.0), 15 * BAR, .4, 0, .6); add(guitar(73, 2.5, .4), 15 * BAR + .02, .25, .3, .5)

# ---------- mixage ----------
L = int(2.2 * SR); tr = np.arange(L) / SR
for ch in range(2):
    ir = lp(rng.normal(0, 1, L), 4500) * np.exp(-tr * 2.8); ir[:int(.025 * SR)] = 0; ir /= np.sqrt(np.sum(ir ** 2))
    M = 1 << int(np.ceil(np.log2(N + L)))
    out[:, ch] += np.fft.irfft(np.fft.rfft(rev[:, ch], M) * np.fft.rfft(ir, M), M)[:N] * .5
for ch in range(2): out[:, ch] += hp(out[:, ch], 2500) * .35
fade = np.ones(N); k = int(1.2 * SR); fade[-k:] = np.linspace(1, 0, k) ** 1.5
fi = int(.15 * SR); fade[:fi] = np.linspace(0, 1, fi)
out *= fade[:, None]
out = np.tanh(out * 1.2) / np.tanh(1.2); out /= np.max(np.abs(out)) * 1.05
with wave.open('music_afropop.wav', 'wb') as w:
    w.setnchannels(2); w.setsampwidth(2); w.setframerate(SR); w.writeframes((out * 32767).astype('<i2').tobytes())
print('ok', T)
