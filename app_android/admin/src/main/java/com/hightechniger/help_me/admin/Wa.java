package com.hightechniger.help_me.admin;

import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.widget.Toast;

/** Ouvre WhatsApp sur la conversation d'un étudiant, avec un message déjà écrit. */
final class Wa {
    private Wa() { }

    static void send(Context c, String phone, String text) {
        String num = Accounts.intlPhone(phone);
        Uri u = Uri.parse("https://api.whatsapp.com/send?" + (num.isEmpty() ? "" : "phone=" + num + "&") + "text=" + Uri.encode(text));
        Intent i = new Intent(Intent.ACTION_VIEW, u);
        for (String pkg : new String[]{"com.whatsapp", "com.whatsapp.w4b"}) {
            try { c.getPackageManager().getPackageInfo(pkg, 0); i.setPackage(pkg); break; } catch (PackageManager.NameNotFoundException ignored) { }
        }
        try { c.startActivity(i); }
        catch (ActivityNotFoundException e) {
            i.setPackage(null);
            try { c.startActivity(i); } catch (ActivityNotFoundException e2) { Toast.makeText(c, "WhatsApp est introuvable.", Toast.LENGTH_LONG).show(); }
        }
    }
}
