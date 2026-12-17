package com.hightechniger.help_me.admin;

import java.security.SecureRandom;
import java.text.Normalizer;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Locale;

/** Outils sans Android : filtres, mots de passe, message d'identifiants. */
public final class Accounts {
    public enum Filter { ALL, ACTIVE, INACTIVE, ONLINE }

    private Accounts() { }

    public static String fold(String s) {
        if (s == null) return "";
        return Normalizer.normalize(s, Normalizer.Form.NFD).replaceAll("\\p{M}", "").toLowerCase(Locale.FRENCH).trim();
    }

    public static List<Account> filter(List<Account> all, Filter f, String query) {
        List<Account> out = new ArrayList<>();
        for (Account a : all) {
            boolean ok = f == Filter.ALL || (f == Filter.ACTIVE && a.active) || (f == Filter.INACTIVE && !a.active) || (f == Filter.ONLINE && a.online);
            if (ok && a.matches(query)) out.add(a);
        }
        // en attente d'activation d'abord, puis les plus récents
        Collections.sort(out, (x, y) -> x.active != y.active ? (x.active ? 1 : -1) : Long.compare(y.createdAt, x.createdAt));
        return out;
    }

    public static int[] counts(List<Account> all) {
        int act = 0, on = 0;
        for (Account a : all) { if (a.active) act++; if (a.online) on++; }
        return new int[]{all.size(), act, all.size() - act, on};
    }

    private static final String ALPHA = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789";

    /** Mot de passe facile à dicter (sans 0/O ni 1/l), 10 caractères avec au moins un chiffre. */
    public static String password(SecureRandom r) {
        StringBuilder b = new StringBuilder();
        for (int i = 0; i < 9; i++) b.append(ALPHA.charAt(r.nextInt(ALPHA.length())));
        b.append((char) ('2' + r.nextInt(8)));
        return b.toString();
    }

    public static boolean validEmail(String e) {
        return e != null && e.trim().matches("[^@\\s]+@[^@\\s]+\\.[^@\\s]+");
    }

    /** Numéro au format international (sans « + ») ; 8 chiffres = numéro du Niger (227). */
    public static String intlPhone(String p) {
        String d = p == null ? "" : p.replaceAll("[^0-9]", "");
        if (d.startsWith("00")) d = d.substring(2);
        if (d.length() == 8) d = "227" + d;
        return d;
    }

    public static String credentialsMessage(String name, String email, String password) {
        return "Bonjour" + (name == null || name.trim().isEmpty() ? "" : " " + name.trim()) + ",\n"
                + "votre compte HELP-ME est prêt.\n\n"
                + "• Identifiant : " + email.trim() + "\n"
                + "• Mot de passe : " + password + "\n\n"
                + "Ouvrez l’application HELP-ME, saisissez ces informations puis appuyez sur « Valider mon accès ».\n"
                + "Le compte fonctionne sur un seul téléphone à la fois.\n"
                + "Assistance : +227 92 08 12 82";
    }
}
