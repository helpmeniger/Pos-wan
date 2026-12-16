/* Leçon animée « En-têtes, pieds de page, zone de texte, lettrine, équations » (code W008, vidéo entete) : phrases 39 à 71 des scènes 1008. */
(function () {
  const T = window.T["W008"];
  // phrase des scènes 1008 -> phrase de entete (« Astuce, … » y forme une seule phrase : 63-64 -> 24, 70-71 -> 30)
  const map = (i, f) => {
    if (i < 39) return null;
    if (i <= 62) return [i - 39, f];
    if (i === 63) return [24, f * 0.2];
    if (i === 64) return [24, 0.2 + f * 0.8];
    if (i <= 69) return [i - 40, f];
    if (i === 70) return [30, f * 0.25];
    return [30, 0.25 + f * 0.75];
  };
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "En-tête et pied de page"], [4, "Double-clic"], [11, "Supprimer"], [15, "Zone de texte"], [20, "Lettrine"], [25, "Équations"]],
    build(E) {
      SC.imgHdr(SC.remap(E, map), 71);
    }
  });
})();
