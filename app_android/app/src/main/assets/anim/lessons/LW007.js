/* Leçon animée « Ajouter des images et des formes dans Word » (code W007, vidéo formeimage) : phrases 0 à 38 des scènes 1008. */
(function () {
  const T = window.T["W007"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Images et formes"], [1, "Insérer une image"], [7, "Insérer une forme"], [12, "Habillage du texte"], [27, "Aligner"], [31, "Supprimer"], [34, "Effets et rotation"]],
    build(E) {
      SC.imgHdr(SC.remap(E, (i, f) => i <= 38 ? [i, f] : null), 38);
    }
  });
})();
