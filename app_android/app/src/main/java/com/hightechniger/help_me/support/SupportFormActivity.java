package com.hightechniger.help_me.support;

import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import androidx.appcompat.app.AppCompatActivity;

import com.hightechniger.help_me.R;
import com.hightechniger.help_me.ui.Ui;

import java.util.ArrayList;
import java.util.List;

/**
 * Formulaire étudiant (proposé au premier lancement et depuis le menu « Assistance HELP-ME ») :
 * l'étudiant indique s'il a déjà un manuel, sinon il peut le commander ; le message part sur
 * le WhatsApp du support HELP-ME, déjà écrit — il ne reste qu'à appuyer sur « Envoyer ».
 */
public class SupportFormActivity extends AppCompatActivity {
    public static final String PREFS = "HelpMeSupport";
    private static final String KEY_SEEN = "form_seen";
    private static final String KEY_SENT = "form_sent";

    private EditText name, phone, city, school, manualNo, qty, address, message;
    private final List<TextView> profileChips = new ArrayList<>(), manualChips = new ArrayList<>(), deliveryChips = new ArrayList<>();
    private LinearLayout hasBox, orderBox, addressBox;
    private String profile = "Étudiant", delivery = "Retrait au bureau HELP-ME";
    private boolean hasManual = true;

    /** Ouvre le formulaire une seule fois (premier lancement de l'application). */
    public static void showOnFirstLaunch(Context c) {
        SharedPreferences sp = c.getSharedPreferences(PREFS, MODE_PRIVATE);
        if (sp.getBoolean(KEY_SEEN, false)) return;
        sp.edit().putBoolean(KEY_SEEN, true).apply();
        c.startActivity(new Intent(c, SupportFormActivity.class));
    }

    public static void open(Context c) { c.startActivity(new Intent(c, SupportFormActivity.class)); }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        Ui.systemBars(this, Ui.BRAND_DARK, false);
        int color = Ui.BRAND;
        ScrollView scroll = new ScrollView(this);
        scroll.setBackgroundColor(Ui.BG);
        scroll.setFillViewport(true);
        LinearLayout page = Ui.column(this);
        int p = Ui.dp(this, 20);
        page.setPadding(p, Ui.dp(this, 26), p, Ui.dp(this, 30));
        scroll.addView(page);

        // ---------------- en-tête
        LinearLayout head = Ui.row(this);
        head.setGravity(Gravity.CENTER_VERTICAL);
        head.addView(Ui.badge(this, R.drawable.ic_m_help, color, 52, false));
        LinearLayout ht = Ui.column(this);
        ht.setPadding(Ui.dp(this, 14), 0, 0, 0);
        ht.addView(Ui.title(this, "Assistance HELP-ME", 22));
        ht.addView(Ui.text(this, "WhatsApp " + SupportForm.SUPPORT_DISPLAY, 14, Ui.MUTED, false));
        head.addView(ht, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        page.addView(head);
        TextView intro = Ui.text(this, "Remplissez ce formulaire : votre demande est envoyée au support HELP-ME par WhatsApp. "
                + "Si vous n’avez pas encore le manuel, vous pouvez le commander ici.", 15, Ui.TEXT, false);
        intro.setPadding(0, Ui.dp(this, 16), 0, Ui.dp(this, 6));
        page.addView(intro);

        // ---------------- identité
        LinearLayout who = section(page, "Vos informations");
        name = field(who, "Nom et prénom *", InputType.TYPE_TEXT_FLAG_CAP_WORDS | InputType.TYPE_TEXT_VARIATION_PERSON_NAME);
        phone = field(who, "Téléphone (WhatsApp) *", InputType.TYPE_CLASS_PHONE);
        city = field(who, "Ville / quartier *", InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        school = field(who, "Établissement ou structure (facultatif)", InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        label(who, "Vous êtes");
        chips(who, profileChips, new String[]{"Élève", "Étudiant", "Fonctionnaire", "Autre"}, 1, v -> profile = v);

        // ---------------- manuel
        LinearLayout man = section(page, "Le manuel HELP-ME");
        label(man, "Avez-vous déjà le manuel HELP-ME ?");
        chips(man, manualChips, new String[]{"Oui, je l’ai", "Non, je veux le commander"}, 0, v -> { hasManual = v.startsWith("Oui"); refresh(); });
        hasBox = Ui.column(this);
        manualNo = field(hasBox, "Numéro inscrit sur votre manuel (facultatif)", InputType.TYPE_CLASS_TEXT);
        man.addView(hasBox);
        orderBox = Ui.column(this);
        qty = field(orderBox, "Nombre de manuels *", InputType.TYPE_CLASS_NUMBER);
        qty.setText("1");
        label(orderBox, "Remise du manuel");
        chips(orderBox, deliveryChips, new String[]{"Retrait au bureau HELP-ME", "Livraison"}, 0, v -> { delivery = v; refresh(); });
        addressBox = Ui.column(this);
        address = field(addressBox, "Adresse de livraison *", InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        orderBox.addView(addressBox);
        man.addView(orderBox);

        // ---------------- message
        LinearLayout msg = section(page, "Votre message (facultatif)");
        message = field(msg, "Question, besoin particulier…", InputType.TYPE_TEXT_FLAG_CAP_SENTENCES | InputType.TYPE_TEXT_FLAG_MULTI_LINE);
        message.setMinLines(3);
        message.setGravity(Gravity.TOP | Gravity.START);

        // ---------------- boutons
        TextView send = Ui.text(this, "Envoyer sur WhatsApp", 16.5f, Color.WHITE, true);
        send.setGravity(Gravity.CENTER);
        send.setPadding(0, Ui.dp(this, 16), 0, Ui.dp(this, 16));
        send.setBackground(Ui.ripple(Ui.rounded(this, Color.parseColor("#1E9E62"), 28), Color.parseColor("#33FFFFFF")));
        Ui.pressable(send);
        send.setOnClickListener(v -> submit());
        page.addView(send, Ui.lpMargins(this, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, 0, 22, 0, 0));
        TextView note = Ui.text(this, "WhatsApp s’ouvre avec votre message déjà écrit : appuyez simplement sur « Envoyer ».", 13, Ui.MUTED, false);
        note.setGravity(Gravity.CENTER);
        note.setPadding(Ui.dp(this, 8), Ui.dp(this, 10), Ui.dp(this, 8), 0);
        page.addView(note);
        TextView later = Ui.text(this, "Plus tard", 15, color, true);
        later.setGravity(Gravity.CENTER);
        later.setPadding(0, Ui.dp(this, 16), 0, Ui.dp(this, 8));
        later.setOnClickListener(v -> finish());
        page.addView(later);

        restore();
        refresh();
        setContentView(scroll);
    }

    private interface Pick { void on(String v); }

    private LinearLayout section(LinearLayout page, String title) {
        TextView t = Ui.text(this, title, 16, Ui.TEXT, true);
        t.setPadding(Ui.dp(this, 4), Ui.dp(this, 20), 0, Ui.dp(this, 8));
        page.addView(t);
        LinearLayout c = Ui.card(this, null);
        page.addView(c);
        return c;
    }

    private void label(LinearLayout parent, String s) {
        TextView t = Ui.text(this, s, 14, Ui.MUTED, true);
        t.setPadding(0, Ui.dp(this, 10), 0, Ui.dp(this, 6));
        parent.addView(t);
    }

    private EditText field(LinearLayout parent, String hint, int type) {
        EditText e = new EditText(this);
        e.setHint(hint);
        e.setInputType(type == InputType.TYPE_CLASS_PHONE || type == InputType.TYPE_CLASS_NUMBER ? type : InputType.TYPE_CLASS_TEXT | type);
        e.setTextSize(15.5f);
        e.setTextColor(Ui.TEXT);
        e.setHintTextColor(Color.parseColor("#98A2B3"));
        e.setBackground(Ui.outlined(this, Color.WHITE, Ui.BORDER, 12));
        int p = Ui.dp(this, 14);
        e.setPadding(p, Ui.dp(this, 12), p, Ui.dp(this, 12));
        parent.addView(e, Ui.lpMargins(this, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, 0, 6, 0, 4));
        return e;
    }

    private void chips(LinearLayout parent, List<TextView> list, String[] values, int selected, Pick pick) {
        LinearLayout wrap = Ui.column(this);
        LinearLayout row = null;
        for (int i = 0; i < values.length; i++) {
            if (i % 2 == 0) { row = Ui.row(this); wrap.addView(row); }
            final String v = values[i];
            TextView c = Ui.text(this, v, 14, Ui.TEXT, true);
            c.setGravity(Gravity.CENTER);
            c.setPadding(Ui.dp(this, 10), Ui.dp(this, 11), Ui.dp(this, 10), Ui.dp(this, 11));
            c.setTag(v);
            c.setOnClickListener(x -> { select(list, v); pick.on(v); });
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1);
            lp.setMargins(Ui.dp(this, 3), Ui.dp(this, 3), Ui.dp(this, 3), Ui.dp(this, 3));
            row.addView(c, lp);
            list.add(c);
        }
        parent.addView(wrap);
        select(list, values[selected]);
    }

    private void select(List<TextView> list, String v) {
        for (TextView c : list) {
            boolean on = v.equals(c.getTag());
            c.setBackground(on ? Ui.rounded(this, Ui.BRAND, 22) : Ui.outlined(this, Color.WHITE, Ui.BORDER, 22));
            c.setTextColor(on ? Color.WHITE : Ui.TEXT);
        }
    }

    private void refresh() {
        hasBox.setVisibility(hasManual ? View.VISIBLE : View.GONE);
        orderBox.setVisibility(hasManual ? View.GONE : View.VISIBLE);
        addressBox.setVisibility(delivery.startsWith("Livraison") ? View.VISIBLE : View.GONE);
    }

    private SupportForm read() {
        SupportForm f = new SupportForm();
        f.name = name.getText().toString();
        f.phone = phone.getText().toString();
        f.city = city.getText().toString();
        f.school = school.getText().toString();
        f.profile = profile;
        f.hasManual = hasManual;
        f.manualNumber = manualNo.getText().toString();
        try { f.quantity = Integer.parseInt(qty.getText().toString().trim()); } catch (NumberFormatException e) { f.quantity = 0; }
        f.delivery = delivery;
        f.address = address.getText().toString();
        f.message = message.getText().toString();
        return f;
    }

    private void submit() {
        SupportForm f = read();
        String miss = f.missing();
        if (miss != null) {
            Toast.makeText(this, "Veuillez remplir : " + miss, Toast.LENGTH_LONG).show();
            return;
        }
        save(f);
        Intent wa = new Intent(Intent.ACTION_VIEW, f.whatsappUri());
        PackageManager pm = getPackageManager();
        for (String pkg : new String[]{"com.whatsapp", "com.whatsapp.w4b"}) {
            try { pm.getPackageInfo(pkg, 0); wa.setPackage(pkg); break; } catch (PackageManager.NameNotFoundException ignored) { }
        }
        try {
            startActivity(wa);
        } catch (ActivityNotFoundException e) {
            wa.setPackage(null);
            try { startActivity(wa); } catch (ActivityNotFoundException e2) {
                Toast.makeText(this, "WhatsApp est introuvable. Écrivez au " + SupportForm.SUPPORT_DISPLAY, Toast.LENGTH_LONG).show();
                return;
            }
        }
        getSharedPreferences(PREFS, MODE_PRIVATE).edit().putBoolean(KEY_SENT, true).apply();
        finish();
    }

    // les informations restent sur le téléphone pour ne pas les retaper
    private void save(SupportForm f) {
        getSharedPreferences(PREFS, MODE_PRIVATE).edit()
                .putString("name", f.name).putString("phone", f.phone).putString("city", f.city)
                .putString("school", f.school).putString("profile", f.profile).apply();
    }

    private void restore() {
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        name.setText(sp.getString("name", ""));
        phone.setText(sp.getString("phone", ""));
        city.setText(sp.getString("city", ""));
        school.setText(sp.getString("school", ""));
        String pr = sp.getString("profile", null);
        if (pr != null) { profile = pr; select(profileChips, pr); }
    }
}
