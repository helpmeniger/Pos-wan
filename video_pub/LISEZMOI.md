# Vidéo publicitaire HELP-ME

`HELP-ME_pub_educatif.mp4` : version calme « éducative » (38,4 s), musique originale `music_edu.py`
(100 BPM, do majeur : piano doux, glockenspiel, cordes pincées, rythme discret), sans secousses ni flashs
(render.js avec SCALE=1.2 et CALM=1). `musique_educative_HELP-ME.mp3` : la musique seule.

`HELP-ME_pub_afropop.mp4` : version afro-pop douce (38,4 s), musique originale `music_afropop.py`
(100 BPM, ré bémol majeur, guitare highlife, voix « ooh », piano électrique, percussions légères) ;
la vidéo est ralentie (variable SCALE=1.2 pour render.js). `musique_afropop_HELP-ME.mp3` : la musique seule.

`HELP-ME_pub_afro.mp4` : version épique avec musique originale afro (`music_afro.py`, 120 BPM :
tambours d'ouverture, log drum, congas, marimba, chœurs et braams de cinéma) ; `musique_afro_HELP-ME.mp3` : la musique seule.

`HELP-ME_pub.mp4` : première version, clip de 32 s au format vertical 1080 × 1920 (statut WhatsApp, TikTok, Reels, Shorts),
30 images/s, avec une musique originale générée par `music.py` (aucun droit d'auteur tiers).

Scènes : logo → « Maîtrisez l'ordinateur » et icônes des logiciels → le manuel et l'application →
scan d'un code-barres qui ouvre la vidéo de la leçon → écrans de l'application → chiffres clés →
contact WhatsApp +227 92 08 12 82.

## Refaire la vidéo

```
python3 music_afro.py                              # musique afro (music_afro.wav) ; music.py = 1re version
python3 -c "s=open('promo.html').read(); open('index.html','w').write(s.replace('__ICONS__', open('icons.json').read()))"
node render.js $PWD/frames 30 0 32                 # images (Playwright + Chromium)
ffmpeg -framerate 30 -i frames/%05d.jpg -i music_afro.wav -c:v libx264 -crf 19 -pix_fmt yuv420p -c:a aac -b:a 192k -shortest HELP-ME_pub.mp4
```

Les textes, couleurs et durées se modifient dans `promo.html` (fonction `render(t)`, temps en secondes).
