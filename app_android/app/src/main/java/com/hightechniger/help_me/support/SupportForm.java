package com.hightechniger.help_me.support;

import android.net.Uri;

/** Contenu du formulaire étudiant et message WhatsApp envoyé au support HELP-ME. */
public final class SupportForm {
    /** Numéro WhatsApp du support HELP-ME (format international, sans « + »). */
    public static final String SUPPORT_NUMBER = "22792081282";
    public static final String SUPPORT_DISPLAY = "+227 92 08 12 82";

    public String name = "", phone = "", city = "", school = "", profile = "", message = "";
    /** true : l'étudiant a déjà un manuel HELP-ME. */
    public boolean hasManual;
    public String manualNumber = "";
    public int quantity = 1;
    /** « Retrait au bureau HELP-ME » ou « Livraison ». */
    public String delivery = "";
    public String address = "";

    /** Champ obligatoire manquant (libellé) ou null si le formulaire est complet. */
    public String missing() {
        if (name.trim().length() < 2) return "Nom et prénom";
        if (phone.replaceAll("[^0-9]", "").length() < 8) return "Téléphone";
        if (city.trim().isEmpty()) return "Ville / quartier";
        if (!hasManual && quantity < 1) return "Nombre de manuels";
        if (!hasManual && delivery.startsWith("Livraison") && address.trim().isEmpty()) return "Adresse de livraison";
        return null;
    }

    public String buildMessage() {
        StringBuilder b = new StringBuilder();
        b.append(hasManual ? "Bonjour HELP-ME, je souhaite activer mon accès à l’application." : "Bonjour HELP-ME, je souhaite commander le manuel HELP-ME.").append('\n');
        b.append('\n').append("*Formulaire étudiant*").append('\n');
        line(b, "Nom et prénom", name);
        line(b, "Téléphone", phone);
        line(b, "Ville / quartier", city);
        line(b, "Établissement", school);
        line(b, "Profil", profile);
        line(b, "A déjà le manuel", hasManual ? "Oui" : "Non");
        if (hasManual) {
            line(b, "N° du manuel", manualNumber);
        } else {
            line(b, "Commande", quantity + " manuel" + (quantity > 1 ? "s" : "") + " HELP-ME");
            line(b, "Remise", delivery);
            if (delivery.startsWith("Livraison")) line(b, "Adresse", address);
        }
        if (!message.trim().isEmpty()) b.append('\n').append("Message : ").append(message.trim()).append('\n');
        b.append('\n').append("Envoyé depuis l’application HELP-ME");
        return b.toString();
    }

    private static void line(StringBuilder b, String k, String v) {
        if (v == null || v.trim().isEmpty()) return;
        b.append("• ").append(k).append(" : ").append(v.trim()).append('\n');
    }

    /** Lien qui ouvre la conversation WhatsApp du support avec le message déjà écrit. */
    public Uri whatsappUri() {
        return Uri.parse("https://api.whatsapp.com/send?phone=" + SUPPORT_NUMBER + "&text=" + Uri.encode(buildMessage()));
    }
}
