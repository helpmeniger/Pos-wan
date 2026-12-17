package com.hightechniger.help_me.admin;

import android.content.Intent;
import android.graphics.Color;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;

import androidx.appcompat.app.AppCompatActivity;

import com.google.firebase.auth.FirebaseAuth;
import com.google.firebase.auth.FirebaseUser;
import com.google.firebase.firestore.FirebaseFirestore;

/**
 * Connexion de l'administrateur. Seuls les comptes listés dans la collection Firestore « admins »
 * (un document par UID) peuvent gérer les étudiants.
 */
public class AdminLoginActivity extends AppCompatActivity {
    private EditText email, password;
    private TextView status, go;
    private ProgressBar wait;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        ScrollView scroll = new ScrollView(this);
        scroll.setFillViewport(true);
        scroll.setBackgroundColor(V.BG);
        LinearLayout page = V.column(this);
        page.setGravity(Gravity.CENTER_HORIZONTAL);
        int p = V.dp(this, 26);
        page.setPadding(p, V.dp(this, 70), p, p);
        scroll.addView(page);

        android.widget.ImageView logo = new android.widget.ImageView(this);
        logo.setImageResource(R.drawable.ic_launcher_fg);
        logo.setBackground(V.round(this, V.BRAND, 26));
        page.addView(logo, new LinearLayout.LayoutParams(V.dp(this, 96), V.dp(this, 96)));
        TextView t = V.text(this, "HELP-ME Admin", 26, V.TEXT, true);
        t.setPadding(0, V.dp(this, 18), 0, V.dp(this, 4));
        page.addView(t);
        TextView s = V.text(this, "Gestion des comptes étudiants", 15, V.MUTED, false);
        page.addView(s);

        LinearLayout card = V.column(this);
        card.setBackground(V.outline(this, Color.WHITE, V.BORDER, 20));
        card.setPadding(V.dp(this, 18), V.dp(this, 18), V.dp(this, 18), V.dp(this, 18));
        page.addView(card, V.lp(this, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, 0, 28, 0, 0));
        email = V.field(this, card, "E-mail administrateur", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_EMAIL_ADDRESS);
        password = V.field(this, card, "Mot de passe", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        go = V.button(this, "Se connecter", V.BRAND, Color.WHITE);
        card.addView(go, V.lp(this, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, 0, 12, 0, 0));
        wait = new ProgressBar(this);
        wait.setVisibility(View.GONE);
        page.addView(wait, V.lp(this, V.dp(this, 36), V.dp(this, 36), 0, 18, 0, 0));
        status = V.text(this, "", 14, V.BAD, false);
        status.setGravity(Gravity.CENTER);
        status.setTextIsSelectable(true);
        page.addView(status, V.lp(this, ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT, 0, 12, 0, 0));
        setContentView(scroll);

        if (!Fb.ready(this)) {
            status.setText("Configuration Firebase absente : ajoutez google-services.json (voir le fichier LISEZMOI de l’application admin) puis recompilez.");
            go.setEnabled(false);
            return;
        }
        go.setOnClickListener(v -> signIn());
        FirebaseUser u = FirebaseAuth.getInstance().getCurrentUser();
        if (u != null) checkAdmin(u);
    }

    private void busy(boolean b) {
        wait.setVisibility(b ? View.VISIBLE : View.GONE);
        go.setEnabled(!b);
        go.setAlpha(b ? .5f : 1f);
    }

    private void signIn() {
        String e = email.getText().toString().trim(), pw = password.getText().toString();
        if (e.isEmpty() || pw.isEmpty()) { status.setText("Saisissez l’e-mail et le mot de passe."); return; }
        status.setText("");
        busy(true);
        FirebaseAuth.getInstance().signInWithEmailAndPassword(e, pw)
                .addOnSuccessListener(r -> checkAdmin(r.getUser()))
                .addOnFailureListener(x -> { busy(false); status.setText("Connexion refusée : " + x.getLocalizedMessage()); });
    }

    private void checkAdmin(FirebaseUser u) {
        busy(true);
        FirebaseFirestore.getInstance().collection("admins").document(u.getUid()).get()
                .addOnSuccessListener(d -> {
                    busy(false);
                    if (d.exists()) {
                        startActivity(new Intent(this, UsersActivity.class));
                        finish();
                    } else {
                        FirebaseAuth.getInstance().signOut();
                        status.setText("Ce compte n’est pas administrateur.\nDans la console Firebase, créez le document admins/" + u.getUid()
                                + " (collection « admins », identifiant = cet UID).");
                    }
                })
                .addOnFailureListener(x -> { busy(false); FirebaseAuth.getInstance().signOut(); status.setText("Accès refusé : " + x.getLocalizedMessage()); });
    }
}
