package com.hightechniger.help_me.admin;

import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.graphics.Color;
import android.os.Bundle;
import android.text.InputType;
import android.view.View;
import android.view.ViewGroup;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import androidx.appcompat.app.AppCompatActivity;

import com.google.firebase.FirebaseApp;
import com.google.firebase.auth.FirebaseAuth;
import com.google.firebase.firestore.FieldValue;
import com.google.firebase.firestore.FirebaseFirestore;

import java.security.SecureRandom;
import java.util.HashMap;
import java.util.Map;

/**
 * Création d'un compte étudiant : identifiant Firebase Authentication + fiche Firestore users/{uid}.
 * La création passe par une deuxième instance Firebase pour que l'administrateur reste connecté.
 */
public class CreateUserActivity extends AppCompatActivity {
    private EditText email, password, name, phone, city, note;
    private CheckBox activeNow;
    private TextView create;
    private ProgressBar wait;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        ScrollView scroll = new ScrollView(this);
        scroll.setBackgroundColor(V.BG);
        LinearLayout page = V.column(this);
        int p = V.dp(this, 18);
        page.setPadding(p, p, p, V.dp(this, 30));
        scroll.addView(page);
        page.addView(V.text(this, "Nouveau compte étudiant", 22, V.TEXT, true));
        TextView intro = V.text(this, "L’étudiant se connecte dans l’application HELP-ME avec cet e-mail et ce mot de passe.", 14, V.MUTED, false);
        intro.setPadding(0, V.dp(this, 6), 0, V.dp(this, 10));
        page.addView(intro);

        LinearLayout card = V.column(this);
        card.setBackground(V.outline(this, Color.WHITE, V.BORDER, 18));
        card.setPadding(V.dp(this, 16), V.dp(this, 12), V.dp(this, 16), V.dp(this, 14));
        page.addView(card);
        name = V.field(this, card, "Nom et prénom", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_WORDS);
        phone = V.field(this, card, "Téléphone (WhatsApp)", InputType.TYPE_CLASS_PHONE);
        city = V.field(this, card, "Ville", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        email = V.field(this, card, "E-mail (identifiant) *", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS);
        LinearLayout pw = V.row(this);
        password = V.field(this, card, "Mot de passe * (6 caractères minimum)", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD);
        card.removeView(password);
        pw.addView(password, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        TextView gen = V.button(this, "Générer", Color.parseColor("#E4ECF8"), V.BRAND);
        gen.setOnClickListener(v -> password.setText(Accounts.password(new SecureRandom())));
        pw.addView(gen, V.lp(this, ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT, 8, 0, 0, 0));
        card.addView(pw);
        note = V.field(this, card, "Note interne (facultatif)", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        activeNow = new CheckBox(this);
        activeNow.setText("Activer le compte tout de suite");
        activeNow.setChecked(true);
        card.addView(activeNow);
        password.setText(Accounts.password(new SecureRandom()));

        create = V.button(this, "Créer le compte", V.OK, Color.WHITE);
        create.setOnClickListener(v -> submit());
        page.addView(create, V.lp(this, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, 0, 18, 0, 0));
        wait = new ProgressBar(this);
        wait.setVisibility(View.GONE);
        page.addView(wait, V.lp(this, V.dp(this, 36), V.dp(this, 36), 0, 14, 0, 0));
        TextView cancel = V.text(this, "Annuler", 15, V.BLUE, true);
        cancel.setPadding(0, V.dp(this, 14), 0, 0);
        cancel.setOnClickListener(v -> finish());
        page.addView(cancel);
        setContentView(scroll);
    }

    private void busy(boolean b) {
        wait.setVisibility(b ? View.VISIBLE : View.GONE);
        create.setEnabled(!b);
        create.setAlpha(b ? .5f : 1f);
    }

    private void submit() {
        String e = email.getText().toString().trim(), pw = password.getText().toString();
        if (!Accounts.validEmail(e)) { email.setError("E-mail invalide"); return; }
        if (pw.length() < 6) { password.setError("6 caractères minimum"); return; }
        busy(true);
        FirebaseApp sec = Fb.creator(this);
        FirebaseAuth auth2 = FirebaseAuth.getInstance(sec);
        auth2.createUserWithEmailAndPassword(e, pw)
                .addOnSuccessListener(r -> {
                    String uid = r.getUser().getUid();
                    auth2.signOut();
                    Map<String, Object> m = new HashMap<>();
                    m.put("email", e);
                    m.put("name", name.getText().toString().trim());
                    m.put("phone", phone.getText().toString().trim());
                    m.put("city", city.getText().toString().trim());
                    m.put("note", note.getText().toString().trim());
                    m.put("isActive", activeNow.isChecked());
                    m.put("isOnline", false);
                    m.put("createdAt", FieldValue.serverTimestamp());
                    if (FirebaseAuth.getInstance().getCurrentUser() != null) m.put("createdBy", FirebaseAuth.getInstance().getCurrentUser().getUid());
                    FirebaseFirestore.getInstance().collection("users").document(uid).set(m)
                            .addOnSuccessListener(v -> { busy(false); done(e, pw); })
                            .addOnFailureListener(x -> { busy(false); fail("Identifiant créé, mais la fiche n’a pas pu être enregistrée : " + x.getLocalizedMessage()); });
                })
                .addOnFailureListener(x -> { busy(false); fail(x.getLocalizedMessage()); });
    }

    private void fail(String msg) {
        new AlertDialog.Builder(this).setTitle("Création impossible").setMessage(msg).setPositiveButton("OK", null).show();
    }

    private void done(String e, String pw) {
        String msg = Accounts.credentialsMessage(name.getText().toString(), e, pw);
        AlertDialog.Builder b = new AlertDialog.Builder(this).setTitle("Compte créé").setMessage(msg)
                .setNeutralButton("Copier", (d, w) -> {
                    ((ClipboardManager) getSystemService(CLIPBOARD_SERVICE)).setPrimaryClip(ClipData.newPlainText("identifiants", msg));
                    Toast.makeText(this, "Copié", Toast.LENGTH_SHORT).show();
                    finish();
                })
                .setNegativeButton("Terminer", (d, w) -> finish());
        if (!phone.getText().toString().trim().isEmpty())
            b.setPositiveButton("Envoyer par WhatsApp", (d, w) -> { Wa.send(this, phone.getText().toString(), msg); finish(); });
        b.setCancelable(false).show();
    }
}
