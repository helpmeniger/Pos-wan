# Vidéo publicitaire HELP-ME

`HELP-ME_pub.mp4` : clip de 32 s au format vertical 1080 × 1920 (statut WhatsApp, TikTok, Reels, Shorts),
30 images/s, avec une musique originale générée par `music.py` (aucun droit d'auteur tiers).

Scènes : logo → « Maîtrisez l'ordinateur » et icônes des logiciels → le manuel et l'application →
scan d'un code-barres qui ouvre la vidéo de la leçon → écrans de l'application → chiffres clés →
contact WhatsApp +227 92 08 12 82.

## Refaire la vidéo

```
python3 music.py                                   # musique (music.wav)
python3 -c "s=open('promo.html').read(); open('index.html','w').write(s.replace('__ICONS__', open('icons.json').read()))"
node render.js $PWD/frames 30 0 32                 # images (Playwright + Chromium)
ffmpeg -framerate 30 -i frames/%05d.jpg -i music.wav -c:v libx264 -crf 19 -pix_fmt yuv420p -c:a aac -b:a 192k -shortest HELP-ME_pub.mp4
```

Les textes, couleurs et durées se modifient dans `promo.html` (fonction `render(t)`, temps en secondes).
