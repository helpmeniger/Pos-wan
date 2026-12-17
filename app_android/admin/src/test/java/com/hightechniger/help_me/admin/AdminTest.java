package com.hightechniger.help_me.admin;

import static org.junit.Assert.*;

import android.app.Activity;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.view.View;

import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.Robolectric;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.annotation.Config;
import org.robolectric.annotation.GraphicsMode;
import org.robolectric.shadows.ShadowLooper;

import java.io.File;
import java.io.FileOutputStream;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

@RunWith(RobolectricTestRunner.class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = 35, qualifiers = "w411dp-h891dp-xxhdpi")
public class AdminTest {
    private static Account acc(String name, String email, String phone, boolean active, boolean online) {
        Map<String, Object> m = new HashMap<>();
        m.put("name", name); m.put("email", email); m.put("phone", phone); m.put("isActive", active); m.put("isOnline", online);
        return Account.from(email, m);
    }

    @Test public void filtersAndSearch() {
        List<Account> all = new ArrayList<>();
        all.add(acc("Awa Exemple", "awa@mail.ne", "90 11 22 33", true, true));
        all.add(acc("Ibrahim Test", "ibra@mail.ne", "", false, false));
        all.add(acc("Mariama Démo", "mari@mail.ne", "91 23 45 67", true, false));
        assertEquals(2, Accounts.filter(all, Accounts.Filter.ACTIVE, "").size());
        assertEquals(1, Accounts.filter(all, Accounts.Filter.INACTIVE, "").size());
        assertEquals(1, Accounts.filter(all, Accounts.Filter.ONLINE, "").size());
        assertEquals("Mariama Démo", Accounts.filter(all, Accounts.Filter.ALL, "mariama demo").get(0).name);
        assertEquals("Awa Exemple", Accounts.filter(all, Accounts.Filter.ALL, "9011").get(0).name);
        assertFalse(Accounts.filter(all, Accounts.Filter.ALL, "").get(0).active);   // en attente d'abord
        assertArrayEquals(new int[]{3, 2, 1, 1}, Accounts.counts(all));
    }

    @Test public void oldFieldNameIsRead() {
        Map<String, Object> m = new HashMap<>();
        m.put("email", "x@mail.ne"); m.put("active", true);
        assertTrue(Account.from("u", m).active);
    }

    @Test public void helpers() {
        String pw = Accounts.password(new SecureRandom());
        assertEquals(10, pw.length());
        assertTrue(pw.matches(".*[0-9].*"));
        assertEquals("22790112233", Accounts.intlPhone("90 11 22 33"));
        assertEquals("22790112233", Accounts.intlPhone("+227 90 11 22 33"));
        assertTrue(Accounts.validEmail("a.b@mail.ne"));
        assertFalse(Accounts.validEmail("ab@"));
        assertTrue(Accounts.credentialsMessage("Awa", "awa@mail.ne", "Abc123").contains("Mot de passe : Abc123"));
    }

    @Test public void screens() throws Exception {
        Activity a = Robolectric.buildActivity(UsersActivity.class, new Intent().putExtra(UsersActivity.EXTRA_DEMO, true)).setup().get();
        shot(a, "admin_users");
        shot(Robolectric.buildActivity(CreateUserActivity.class).setup().get(), "admin_create");
    }

    static void shot(Activity a, String name) throws Exception {
        ShadowLooper.idleMainLooper(2, java.util.concurrent.TimeUnit.SECONDS);
        View root = a.getWindow().getDecorView();
        Bitmap b = Bitmap.createBitmap(root.getWidth(), root.getHeight(), Bitmap.Config.ARGB_8888);
        root.draw(new Canvas(b));
        File out = new File("build/shots");
        out.mkdirs();
        try (FileOutputStream f = new FileOutputStream(new File(out, name + ".png"))) { b.compress(Bitmap.CompressFormat.PNG, 100, f); }
    }
}
