package com.hightechniger.help_me;

import static org.junit.Assert.*;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import com.hightechniger.help_me.support.SupportForm;
import com.hightechniger.help_me.support.SupportFormActivity;
import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.Robolectric;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.annotation.Config;
import org.robolectric.annotation.GraphicsMode;

/** Formulaire étudiant : message WhatsApp vers le support HELP-ME. */
@RunWith(RobolectricTestRunner.class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = 35, qualifiers = "w411dp-h891dp-xxhdpi")
public class SupportFormTest {
    private SupportForm sample() {
        SupportForm f = new SupportForm();
        f.name = "Awa Exemple"; f.phone = "90 00 00 00"; f.city = "Niamey, Plateau"; f.profile = "Étudiant";
        return f;
    }

    @Test public void orderMessageGoesToSupportNumber() {
        SupportForm f = sample();
        f.hasManual = false; f.quantity = 2; f.delivery = "Livraison"; f.address = "Rue 12, porte 4";
        assertNull(f.missing());
        String m = f.buildMessage();
        assertTrue(m.contains("commander le manuel"));
        assertTrue(m.contains("2 manuels HELP-ME"));
        assertTrue(m.contains("Rue 12, porte 4"));
        Uri u = f.whatsappUri();
        assertEquals("22792081282", u.getQueryParameter("phone"));
        assertEquals(m, u.getQueryParameter("text"));
    }

    @Test public void requiredFields() {
        SupportForm f = new SupportForm();
        assertEquals("Nom et prénom", f.missing());
        f = sample(); f.hasManual = false; f.quantity = 1; f.delivery = "Livraison";
        assertEquals("Adresse de livraison", f.missing());
        f = sample(); f.hasManual = true;
        assertNull(f.missing());
        assertTrue(f.buildMessage().contains("A déjà le manuel : Oui"));
    }

    @Test public void screen() throws Exception {
        Activity a = Robolectric.buildActivity(SupportFormActivity.class, new Intent()).setup().get();
        ScreensTest.shot(a, "support_form", 0);
    }
}
