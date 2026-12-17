package com.hightechniger.help_me.admin;

import android.content.Context;
import com.google.firebase.FirebaseApp;

/** Accès à Firebase (configuré par admin/build.gradle à partir de google-services.json). */
final class Fb {
    private Fb() { }

    static boolean ready(Context c) {
        try { return !FirebaseApp.getApps(c).isEmpty() || FirebaseApp.initializeApp(c) != null; }
        catch (RuntimeException e) { return false; }
    }

    /** Deuxième instance Firebase : crée les comptes sans déconnecter l'administrateur. */
    static FirebaseApp creator(Context c) {
        for (FirebaseApp a : FirebaseApp.getApps(c)) if ("creator".equals(a.getName())) return a;
        return FirebaseApp.initializeApp(c, FirebaseApp.getInstance().getOptions(), "creator");
    }
}
