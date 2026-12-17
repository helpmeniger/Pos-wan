package com.hightechniger.help_me.admin;

import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Intent;
import android.graphics.Color;
import android.os.Bundle;
import android.text.Editable;
import android.text.InputType;
import android.text.TextWatcher;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import androidx.appcompat.app.AppCompatActivity;
import androidx.appcompat.widget.SwitchCompat;
import androidx.recyclerview.widget.LinearLayoutManager;
import androidx.recyclerview.widget.RecyclerView;

import com.google.firebase.auth.FirebaseAuth;
import com.google.firebase.firestore.DocumentSnapshot;
import com.google.firebase.firestore.FieldValue;
import com.google.firebase.firestore.FirebaseFirestore;
import com.google.firebase.firestore.ListenerRegistration;

import java.text.DateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/** Liste des comptes étudiants : recherche, filtres, activation, appareil, création. */
public class UsersActivity extends AppCompatActivity {
    /** Données d'exemple (tests et captures d'écran), sans Firebase. */
    public static final String EXTRA_DEMO = "demo";

    private final List<Account> all = new ArrayList<>();
    private List<Account> shown = new ArrayList<>();
    private Accounts.Filter filter = Accounts.Filter.ALL;
    private String query = "";
    private final TextView[] stat = new TextView[4];
    private final List<TextView> chips = new ArrayList<>();
    private TextView empty;
    private Adapter adapter;
    private ListenerRegistration reg;
    private boolean demo;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        demo = getIntent().getBooleanExtra(EXTRA_DEMO, false);
        FrameLayout frame = new FrameLayout(this);
        LinearLayout root = V.column(this);
        root.setBackgroundColor(V.BG);
        frame.addView(root);

        // ---------------- en-tête
        LinearLayout head = V.column(this);
        head.setBackgroundColor(V.BRAND);
        head.setPadding(V.dp(this, 18), V.dp(this, 18), V.dp(this, 18), V.dp(this, 16));
        LinearLayout top = V.row(this);
        LinearLayout tt = V.column(this);
        tt.addView(V.text(this, "Comptes étudiants", 22, Color.WHITE, true));
        String who = demo ? "admin@helpme.ne" : FirebaseAuth.getInstance().getCurrentUser() != null ? FirebaseAuth.getInstance().getCurrentUser().getEmail() : "";
        tt.addView(V.text(this, "Administrateur : " + who, 13, Color.parseColor("#C9D8F0"), false));
        top.addView(tt, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        TextView out = V.text(this, "Déconnexion", 13.5f, Color.WHITE, true);
        out.setPadding(V.dp(this, 12), V.dp(this, 8), V.dp(this, 12), V.dp(this, 8));
        out.setBackground(V.ripple(V.round(this, Color.parseColor("#2F63B0"), 16)));
        out.setOnClickListener(v -> logout());
        top.addView(out);
        head.addView(top);
        LinearLayout stats = V.row(this);
        String[] lab = {"Comptes", "Actifs", "Désactivés", "En ligne"};
        for (int i = 0; i < 4; i++) {
            LinearLayout b = V.column(this);
            b.setGravity(Gravity.CENTER);
            b.setPadding(0, V.dp(this, 10), 0, V.dp(this, 10));
            b.setBackground(V.round(this, Color.parseColor("#2A5CA6"), 14));
            stat[i] = V.text(this, "0", 22, Color.WHITE, true);
            b.addView(stat[i]);
            b.addView(V.text(this, lab[i], 12, Color.parseColor("#C9D8F0"), false));
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1);
            lp.setMargins(i == 0 ? 0 : V.dp(this, 4), V.dp(this, 14), i == 3 ? 0 : V.dp(this, 4), 0);
            stats.addView(b, lp);
        }
        head.addView(stats);
        root.addView(head);

        // ---------------- recherche et filtres
        LinearLayout tools = V.column(this);
        tools.setPadding(V.dp(this, 14), V.dp(this, 8), V.dp(this, 14), 0);
        EditText search = V.field(this, tools, "Rechercher : nom, e-mail, téléphone, ville", InputType.TYPE_CLASS_TEXT);
        search.addTextChangedListener(new TextWatcher() {
            public void beforeTextChanged(CharSequence s, int a, int b, int c) { }
            public void onTextChanged(CharSequence s, int a, int b, int c) { }
            public void afterTextChanged(Editable s) { query = s.toString(); refresh(); }
        });
        LinearLayout fr = V.row(this);
        String[] fl = {"Tous", "Actifs", "Désactivés", "En ligne"};
        for (int i = 0; i < 4; i++) {
            final Accounts.Filter f = Accounts.Filter.values()[i];
            TextView c = V.text(this, fl[i], 13.5f, V.TEXT, true);
            c.setGravity(Gravity.CENTER);
            c.setPadding(0, V.dp(this, 8), 0, V.dp(this, 8));
            c.setOnClickListener(v -> { filter = f; refresh(); });
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1);
            lp.setMargins(V.dp(this, 3), V.dp(this, 2), V.dp(this, 3), V.dp(this, 6));
            fr.addView(c, lp);
            chips.add(c);
        }
        tools.addView(fr);
        root.addView(tools);

        // ---------------- liste
        FrameLayout listBox = new FrameLayout(this);
        RecyclerView list = new RecyclerView(this);
        list.setLayoutManager(new LinearLayoutManager(this));
        list.setClipToPadding(false);
        list.setPadding(V.dp(this, 12), 0, V.dp(this, 12), V.dp(this, 96));
        adapter = new Adapter();
        list.setAdapter(adapter);
        listBox.addView(list);
        empty = V.text(this, "Chargement…", 15, V.MUTED, false);
        empty.setGravity(Gravity.CENTER);
        listBox.addView(empty, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, V.dp(this, 120)));
        root.addView(listBox, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));

        // ---------------- bouton « nouveau compte »
        TextView add = V.button(this, "+  Nouveau compte", V.OK, Color.WHITE);
        add.setElevation(V.dp(this, 6));
        add.setOnClickListener(v -> startActivity(new Intent(this, CreateUserActivity.class)));
        FrameLayout.LayoutParams ap = new FrameLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM | Gravity.END);
        ap.setMargins(0, 0, V.dp(this, 18), V.dp(this, 22));
        frame.addView(add, ap);
        setContentView(frame);

        if (demo) loadDemo(); else listen();
        refresh();
    }

    private void listen() {
        reg = FirebaseFirestore.getInstance().collection("users").addSnapshotListener((snap, err) -> {
            if (err != null) { empty.setText("Lecture impossible : " + err.getLocalizedMessage()); empty.setVisibility(View.VISIBLE); return; }
            if (snap == null) return;
            all.clear();
            for (DocumentSnapshot d : snap.getDocuments()) if (d.getData() != null) all.add(Account.from(d.getId(), d.getData()));
            refresh();
        });
    }

    @Override
    protected void onDestroy() {
        if (reg != null) reg.remove();
        super.onDestroy();
    }

    private void loadDemo() {
        String[][] s = {{"Awa Exemple", "awa.exemple@mail.ne", "90 11 22 33", "Niamey", "1", "1"}, {"Ibrahim Test", "ibrahim.test@mail.ne", "96 00 11 22", "Zinder", "0", "0"},
                {"Mariama Démo", "mariama.demo@mail.ne", "91 23 45 67", "Maradi", "1", "0"}, {"", "eleve42@mail.ne", "", "Dosso", "1", "0"},
                {"Ousmane Exemple", "ousmane.ex@mail.ne", "88 77 66 55", "Tahoua", "0", "0"}};
        long now = System.currentTimeMillis();
        for (int i = 0; i < s.length; i++) {
            Map<String, Object> m = new HashMap<>();
            m.put("name", s[i][0]); m.put("email", s[i][1]); m.put("phone", s[i][2]); m.put("city", s[i][3]);
            m.put("isActive", "1".equals(s[i][4])); m.put("isOnline", "1".equals(s[i][5])); m.put("createdAt", now - i * 86400000L);
            all.add(Account.from("demo" + i, m));
        }
    }

    private void refresh() {
        shown = Accounts.filter(all, filter, query);
        int[] c = Accounts.counts(all);
        for (int i = 0; i < 4; i++) stat[i].setText(String.valueOf(c[i]));
        for (int i = 0; i < chips.size(); i++) {
            boolean on = Accounts.Filter.values()[i] == filter;
            chips.get(i).setBackground(on ? V.round(this, V.BLUE, 18) : V.outline(this, Color.WHITE, V.BORDER, 18));
            chips.get(i).setTextColor(on ? Color.WHITE : V.TEXT);
        }
        adapter.notifyDataSetChanged();
        if (reg != null || demo) {
            empty.setText(all.isEmpty() ? "Aucun compte pour le moment.\nAppuyez sur « Nouveau compte »." : "Aucun compte ne correspond.");
            empty.setVisibility(shown.isEmpty() ? View.VISIBLE : View.GONE);
        }
    }

    // ---------------------------------------------------------------- actions
    private void update(Account a, Map<String, Object> m, String done) {
        if (demo) {
            if (m.containsKey("isActive")) a.active = (Boolean) m.get("isActive");
            if (m.containsKey("isOnline")) a.online = (Boolean) m.get("isOnline");
            refresh();
            return;
        }
        m.put("updatedAt", FieldValue.serverTimestamp());
        FirebaseFirestore.getInstance().collection("users").document(a.uid).update(m)
                .addOnSuccessListener(v -> Toast.makeText(this, done, Toast.LENGTH_SHORT).show())
                .addOnFailureListener(e -> { Toast.makeText(this, "Échec : " + e.getLocalizedMessage(), Toast.LENGTH_LONG).show(); refresh(); });
    }

    private void setActive(Account a, boolean on) {
        Map<String, Object> m = new HashMap<>();
        m.put("isActive", on);
        // activer : l'étudiant peut se connecter sur un appareil ; désactiver : sa session est fermée à distance
        m.put("isOnline", false);
        update(a, m, on ? "Compte activé" : "Compte désactivé");
    }

    private void actions(Account a) {
        List<String> items = new ArrayList<>();
        List<Runnable> run = new ArrayList<>();
        items.add(a.active ? "Désactiver le compte" : "Activer le compte"); run.add(() -> setActive(a, !a.active));
        items.add("Libérer l’appareil (connexion sur un autre téléphone)"); run.add(() -> {
            Map<String, Object> m = new HashMap<>(); m.put("isOnline", false); update(a, m, "Appareil libéré");
        });
        items.add("Modifier les informations"); run.add(() -> edit(a));
        items.add("Envoyer un lien de nouveau mot de passe"); run.add(() -> {
            if (demo) return;
            FirebaseAuth.getInstance().sendPasswordResetEmail(a.email)
                    .addOnSuccessListener(v -> Toast.makeText(this, "E-mail envoyé à " + a.email, Toast.LENGTH_LONG).show())
                    .addOnFailureListener(e -> Toast.makeText(this, "Échec : " + e.getLocalizedMessage(), Toast.LENGTH_LONG).show());
        });
        if (!a.phone.isEmpty()) { items.add("Écrire sur WhatsApp"); run.add(() -> Wa.send(this, a.phone, "Bonjour " + a.label() + ", ici le support HELP-ME. ")); }
        items.add("Copier l’identifiant"); run.add(() -> {
            ((ClipboardManager) getSystemService(CLIPBOARD_SERVICE)).setPrimaryClip(ClipData.newPlainText("e-mail", a.email));
            Toast.makeText(this, "Copié", Toast.LENGTH_SHORT).show();
        });
        items.add("Supprimer la fiche"); run.add(() -> confirmDelete(a));
        new AlertDialog.Builder(this).setTitle(a.label())
                .setItems(items.toArray(new String[0]), (d, w) -> run.get(w).run())
                .setNegativeButton("Fermer", null).show();
    }

    private void edit(Account a) {
        LinearLayout box = V.column(this);
        box.setPadding(V.dp(this, 20), V.dp(this, 8), V.dp(this, 20), 0);
        EditText n = V.field(this, box, "Nom et prénom", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_WORDS);
        EditText ph = V.field(this, box, "Téléphone", InputType.TYPE_CLASS_PHONE);
        EditText ci = V.field(this, box, "Ville", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        EditText no = V.field(this, box, "Note interne (paiement, manuel remis…)", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        n.setText(a.name); ph.setText(a.phone); ci.setText(a.city); no.setText(a.note);
        new AlertDialog.Builder(this).setTitle("Modifier — " + a.email).setView(box)
                .setPositiveButton("Enregistrer", (d, w) -> {
                    Map<String, Object> m = new HashMap<>();
                    m.put("name", n.getText().toString().trim()); m.put("phone", ph.getText().toString().trim());
                    m.put("city", ci.getText().toString().trim()); m.put("note", no.getText().toString().trim());
                    update(a, m, "Informations enregistrées");
                })
                .setNegativeButton("Annuler", null).show();
    }

    private void confirmDelete(Account a) {
        new AlertDialog.Builder(this).setTitle("Supprimer la fiche ?")
                .setMessage("La fiche de " + a.label() + " sera supprimée : l’étudiant ne pourra plus se connecter (« Compte introuvable »).\n\n"
                        + "L’identifiant de connexion reste dans Firebase Authentication ; supprimez-le aussi depuis la console Firebase si besoin.")
                .setPositiveButton("Supprimer", (d, w) -> {
                    if (demo) { all.remove(a); refresh(); return; }
                    FirebaseFirestore.getInstance().collection("users").document(a.uid).delete()
                            .addOnSuccessListener(v -> Toast.makeText(this, "Fiche supprimée", Toast.LENGTH_SHORT).show())
                            .addOnFailureListener(e -> Toast.makeText(this, "Échec : " + e.getLocalizedMessage(), Toast.LENGTH_LONG).show());
                })
                .setNegativeButton("Annuler", null).show();
    }

    private void logout() {
        if (!demo) FirebaseAuth.getInstance().signOut();
        startActivity(new Intent(this, AdminLoginActivity.class));
        finish();
    }

    // ---------------------------------------------------------------- lignes
    private class Adapter extends RecyclerView.Adapter<Adapter.H> {
        class H extends RecyclerView.ViewHolder {
            final TextView av, name, sub, state, online;
            final SwitchCompat sw;
            H(LinearLayout v, TextView av, TextView name, TextView sub, TextView state, TextView online, SwitchCompat sw) {
                super(v); this.av = av; this.name = name; this.sub = sub; this.state = state; this.online = online; this.sw = sw;
            }
        }

        @Override public int getItemCount() { return shown.size(); }

        @Override public H onCreateViewHolder(ViewGroup parent, int type) {
            LinearLayout row = V.row(UsersActivity.this);
            row.setBackground(V.ripple(V.outline(UsersActivity.this, Color.WHITE, V.BORDER, 16)));
            row.setPadding(V.dp(UsersActivity.this, 12), V.dp(UsersActivity.this, 12), V.dp(UsersActivity.this, 8), V.dp(UsersActivity.this, 12));
            RecyclerView.LayoutParams lp = new RecyclerView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            lp.setMargins(0, V.dp(UsersActivity.this, 5), 0, V.dp(UsersActivity.this, 5));
            row.setLayoutParams(lp);
            TextView av = V.text(UsersActivity.this, "", 16, Color.WHITE, true);
            av.setGravity(Gravity.CENTER);
            row.addView(av, new LinearLayout.LayoutParams(V.dp(UsersActivity.this, 44), V.dp(UsersActivity.this, 44)));
            LinearLayout mid = V.column(UsersActivity.this);
            mid.setPadding(V.dp(UsersActivity.this, 12), 0, V.dp(UsersActivity.this, 6), 0);
            TextView name = V.text(UsersActivity.this, "", 15.5f, V.TEXT, true);
            name.setSingleLine(true);
            TextView sub = V.text(UsersActivity.this, "", 12.5f, V.MUTED, false);
            LinearLayout pills = V.row(UsersActivity.this);
            pills.setPadding(0, V.dp(UsersActivity.this, 6), 0, 0);
            TextView state = V.pill(UsersActivity.this, "", V.OK), online = V.pill(UsersActivity.this, "En ligne", V.BLUE);
            pills.addView(state);
            pills.addView(online, V.lp(UsersActivity.this, ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT, 6, 0, 0, 0));
            mid.addView(name); mid.addView(sub); mid.addView(pills);
            row.addView(mid, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
            SwitchCompat sw = new SwitchCompat(UsersActivity.this);
            row.addView(sw);
            return new H(row, av, name, sub, state, online, sw);
        }

        @Override public void onBindViewHolder(H h, int pos) {
            Account a = shown.get(pos);
            h.av.setText(a.initials());
            h.av.setBackground(V.round(UsersActivity.this, a.active ? V.BLUE : Color.parseColor("#9AA5B5"), 22));
            h.name.setText(a.label());
            StringBuilder s = new StringBuilder(a.email);
            if (!a.phone.isEmpty()) s.append("\n").append(a.phone);
            if (!a.city.isEmpty()) s.append(a.phone.isEmpty() ? "\n" : " · ").append(a.city);
            if (a.createdAt > 0) s.append("\nCréé le ").append(DateFormat.getDateInstance(DateFormat.MEDIUM, Locale.FRANCE).format(new Date(a.createdAt)));
            h.sub.setText(s);
            h.state.setText(a.active ? "Actif" : "Désactivé");
            h.state.setTextColor(a.active ? V.OK : V.BAD);
            h.state.setBackground(V.round(UsersActivity.this, a.active ? Color.parseColor("#E3F4EC") : Color.parseColor("#FBE6E6"), 12));
            h.online.setVisibility(a.online ? View.VISIBLE : View.GONE);
            h.sw.setOnCheckedChangeListener(null);
            h.sw.setChecked(a.active);
            h.sw.setContentDescription(a.active ? "Désactiver " + a.label() : "Activer " + a.label());
            h.sw.setOnCheckedChangeListener((b, on) -> setActive(a, on));
            h.itemView.setOnClickListener(v -> actions(a));
        }
    }
}
