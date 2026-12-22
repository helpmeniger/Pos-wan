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

## Version « Manuel » (HELP-ME_pub_manuel.mp4, 52,8 s)

Présente les deux manuels avec les photos fournies et des passages de la vidéo du manuel (VID-20261221-WA0281.mp4).

- Page : `promo2.html` ; musique : `music_manuel.py` (même style éducatif, 22 mesures à 100 BPM).
- Nouveautés 2026 (24 → 33,6 s) : les 9 modules de l'application (badge « NOUVEAU » sur l'IA) puis des pages du manuel 2026 (`img/n_p*.jpg`, extraites du PDF : IA p. 157, prompt p. 169, cybersécurité p. 64, fonctions Excel p. 143, Windows 11 p. 36).
- Images recadrées : `img/m_*.jpg` (couvertures vertes et bleues, pages ouvertes, affiche, photo d'événement).
- Les passages vidéo ne sont pas versionnés. Pour les recréer (dossier `clips/`, depuis la vidéo source `SRC`) :

```bash
for c in "A 0.4 4.2" "B 6.4 1.8" "C 8.5 5.5" "D 20.2 3.8"; do set -- $c; mkdir -p clips/$1 clips/$1bg
  ffmpeg -ss $2 -t $3 -i SRC -vf "fps=30,scale=1000:-2" -q:v 3 clips/$1/%04d.jpg
  ffmpeg -ss $2 -t $3 -i SRC -vf "fps=30,crop=405:720,scale=1080:1920,gblur=sigma=40,eq=brightness=0.04:saturation=0.8" -q:v 5 clips/$1bg/%04d.jpg
done
python3 music_manuel.py
PAGE=promo2.html node render.js fr2 30 0 52.8
ffmpeg -framerate 30 -i fr2/%05d.jpg -i music_manuel.wav -c:v libx264 -crf 20 -pix_fmt yuv420p -c:a aac -shortest HELP-ME_pub_manuel.mp4
```
