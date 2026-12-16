/* Leçon animée « Images, formes, en-têtes, zone de texte, lettrine, équations » (code-barres 1008, vidéo code2018). */
(function () {
  const T = window.T["1008"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Images et formes"], [1, "Insérer une image"], [7, "Insérer une forme"], [12, "Habillage du texte"], [27, "Aligner"], [31, "Supprimer"], [34, "Effets et rotation"],
            [39, "En-tête et pied de page"], [54, "Zone de texte"], [59, "Lettrine"], [65, "Équations"]],
    build(E) {
      SC.imgHdr(E);
    }
  });
})();
