package com.hightechniger.help_me.admin;

import java.util.Locale;
import java.util.Map;

/** Fiche d'un étudiant (document Firestore users/{uid}). */
public class Account {
    public String uid = "", email = "", name = "", phone = "", city = "", note = "";
    /** Compte autorisé par HELP-ME (false : connexion refusée, session fermée à distance). */
    public boolean active;
    /** Une session est ouverte sur un appareil (bloque la connexion sur un autre appareil). */
    public boolean online;
    public long createdAt;

    public static Account from(String uid, Map<String, Object> d) {
        Account a = new Account();
        a.uid = uid;
        a.email = str(d.get("email"));
        a.name = str(d.get("name"));
        a.phone = str(d.get("phone"));
        a.city = str(d.get("city"));
        a.note = str(d.get("note"));
        Object act = d.containsKey("isActive") ? d.get("isActive") : d.get("active");
        a.active = Boolean.TRUE.equals(act);
        a.online = Boolean.TRUE.equals(d.get("isOnline"));
        Object c = d.get("createdAt");
        if (c instanceof com.google.firebase.Timestamp) a.createdAt = ((com.google.firebase.Timestamp) c).toDate().getTime();
        else if (c instanceof Number) a.createdAt = ((Number) c).longValue();
        return a;
    }

    private static String str(Object o) { return o == null ? "" : String.valueOf(o); }

    public String label() { return name.trim().isEmpty() ? email : name.trim(); }

    public String initials() {
        String s = label().trim();
        if (s.isEmpty()) return "?";
        String[] p = s.split("[\\s@._-]+");
        String r = p[0].substring(0, 1) + (p.length > 1 && !p[1].isEmpty() ? p[1].substring(0, 1) : "");
        return r.toUpperCase(Locale.FRENCH);
    }

    /** Recherche sans tenir compte des majuscules, des accents ni des espaces du téléphone. */
    public boolean matches(String q) {
        if (q == null || q.trim().isEmpty()) return true;
        String n = Accounts.fold(q);
        String digits = q.replaceAll("[^0-9]", "");
        return Accounts.fold(name).contains(n) || Accounts.fold(email).contains(n) || Accounts.fold(city).contains(n)
                || (!digits.isEmpty() && phone.replaceAll("[^0-9]", "").contains(digits));
    }
}
